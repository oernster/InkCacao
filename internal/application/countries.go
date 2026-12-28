package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/lands"
)

// dotted are the places of a country.
func (b *Book) dotted(code string) (out []lands.Dot) {
	for _, d := range b.Dots {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// frame is the part of the world a country's map shows at first, with room to step back; also its middle.
func (b *Book) frame(l *lands.Land) (geography.Extent, geography.Place) {
	const u, around, leastDegrees, doubled = geography.UnitsPerDegree, .08, .06, 2
	on := b.Outlines.Main(b.Outlines.Land(l.Code))
	e := geography.Extent{West: float64(on.West) / u, East: float64(on.East) / u, South: float64(on.South) / u, North: float64(on.North) / u, Squeeze: 1, MostZoom: 2 * closest}
	for _, d := range b.dotted(l.Code) {
		e.West, e.East, e.South, e.North = min(e.West, d.Lon), max(e.East, d.Lon), min(e.South, d.Lat), max(e.North, d.Lat)
	}
	wide, tall := max((e.East-e.West)*around, leastDegrees), max((e.North-e.South)*around, leastDegrees)
	e.West, e.East, e.South, e.North = e.West-wide, e.East+wide, e.South-tall, e.North+tall
	return widened(e, doubled), geography.Place{Lon: (e.West + e.East) / 2, Lat: (e.South + e.North) / 2}
}

// widened is an extent with room to step back from it, held within the world.
func widened(e geography.Extent, by float64) geography.Extent {
	const world, pole = 180, 85
	wide, tall := (e.East-e.West)*(by-1)/2, (e.North-e.South)*(by-1)/2
	e.West, e.East = max(e.West-wide, -world), min(e.East+wide, world)
	e.South, e.North = max(e.South-tall, -pole), min(e.North+tall, pole)
	return e
}

// ashore is where a map of a country brought closer looks: at the first of its places, else at the middle of its
// largest piece.
func (b *Book) ashore(l *lands.Land, dots []lands.Dot) geography.Place {
	if len(dots) > 0 {
		return geography.Place{Lon: dots[0].Lon, Lat: dots[0].Lat}
	}
	wide := func(o geography.Box) float64 { return max(o.East-o.West, o.North-o.South) }
	var on geography.Box
	for _, n := range b.Outlines.Land(l.Code).Rings {
		if o := b.Outlines.Rings[n].Box; wide(o) > wide(on) {
			on = o
		}
	}
	const u, half = geography.UnitsPerDegree, 2
	return geography.Place{Lon: (on.West + on.East) / half / u, Lat: (on.South + on.North) / half / u}
}

// stepped is how much closer a country's map is brought and the furthest it steps back; a small land stays, since it would be lost in the sea if
// the map stepped back.
func (b *Book) stepped(l *lands.Land, d leaves.Reckoner) (now, least int) {
	const small = 2 * geography.UnitsPerDegree
	if on := b.Outlines.Main(b.Outlines.Land(l.Code)); max(on.East-on.West, on.North-on.South) < small {
		return max(d.At(closerDial), 0), 0
	}
	return d.At(closerDial), -wider
}

// mapped is a country's map with some places by number, closer or wider; each opens its page (FR-025).
func (b *Book) mapped(l *lands.Land, dots []lands.Dot, closer int) leaves.Drawing {
	of, middle := b.frame(l)
	if closer > 0 { // what is between two islands is sea
		middle = b.ashore(l, dots)
	}
	view := geography.View{Middle: middle, Zoom: closer + 1}
	fills := map[string]leaves.Fill{l.Code: {Hue: leaves.White, Pattern: "dots"}}
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Fills: fills, Edge: 3}}
		on := of.On(view, int(r.W), int(r.H))
		for i, p := range dots {
			const round, edge, drop, px = 24, 4, 12, 32
			if x, y := on.Pixel(geography.Place{Lon: p.Lon, Lat: p.Lat}); x > round && y > round && x < r.W-round && y < r.H-round {
				out = append(out, leaves.Disc{X: x, Y: y, R: round, Fill: leaves.Fill{Hue: leaves.Yellow}, Edge: edge}, leaves.Text{Words: figure(i + 1), X: x, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
			}
		}
		return out
	}
}

// row is what a Ref names as a row of a list, with its date where it is a moment.
func (b *Book) row(ref told.Ref) leaves.Item {
	of := b.Almanac.One(ref)
	out := leaves.Item{Name: of.Name, Under: of.Under, Act: b.pages.Act(ref)}
	if sort, id := ref.Of(); sort == almanac.MomentSort {
		m := b.Almanac.Moments.One(id)
		out.Before, out.Under = m.Date, m.Place
	}
	return out
}

// common are the words in the names of places that name no one place.
var common = map[string]bool{"Region": true, "Department": true, "District": true, "Province": true, "Regency": true, "Parish": true, "State": true, "River": true, "Autonomous": true, "Central": true, "Centre": true}

// names says whether a sentence names a place, so that it is not taken for one about the whole country.
func names(sentence, called string) bool {
	return slices.ContainsFunc(strings.FieldsFunc(called, func(r rune) bool { return r == ' ' || r == '-' }), func(w string) bool {
		return len(w) > len("the") && !common[w] && strings.Contains(sentence, w)
	})
}

// dateWide is how wide the dates before the names of moments are.
const dateWide = 300

// country is the page of one (FR-025, FR-026): its map with its places, its harvests by year and what is told of it.
func (b *Book) country(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil {
		return leaves.Leaf{}, false
	}
	const numbered, wordsMost = 8, 3
	kinds, shown := b.labourHere(l), 4
	if len(kinds) > 0 {
		shown = 3
	}
	dots := b.dotted(id)
	out := leaves.Leaf{Title: l.Name, Kind: compendium.Sourced, Credit: fao + ". Words: " + wiki + ". " + outlines, Middle: back(World)}
	var left, right, under []leaves.Block
	if b.Outlines.Land(id) != nil {
		now, least := b.stepped(l, d)
		left = append(left, leaves.Draw{What: b.mapped(l, dots, now), Low: 300, Most: 900, Weight: 2})
		out.Foot = zoomed(now, least)
	}
	items := leaves.Items{First: 60, Low: 56, Most: 74}
	var words []string
	for i, p := range dots {
		of := b.one(place, p.ID)
		if i < numbered {
			items.Rows = append(items.Rows, leaves.Item{Before: figure(i + 1), Name: of.Name, Act: b.pages.Act(told.Ref(place + "/" + p.ID))})
		}
		if i := slices.IndexFunc(of.Says(), func(s string) bool { return names(s, of.Name) }); i >= 0 && len(words) < wordsMost {
			words = append(words, of.Says()[i])
		}
	}
	if len(items.Rows) > 0 {
		left = append(left, items)
	}
	if len(dots) > numbered {
		left = append(left, aside(fmt.Sprintf("Places lists the other %d.", len(dots)-numbered)))
	}
	if s := l.Harvest; s != nil {
		unit, drawing := b.yearly(s, leaves.Orange)
		right = []leaves.Block{bar("Harvest of cacao", unit), leaves.Draw{What: drawing, Low: 210, Most: 430, Weight: 2},
			leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Orange}, Words: "official"}, {Fill: leaves.Fill{Hue: leaves.White, Pattern: "up"}, Words: "not official"}}}, leaves.Facts{Rows: [][2]string{{"In " + figure(d.At(yearDial)), harvested(l, d.At(yearDial))}}}}
		out.Foot = append(out.Foot, way("Its figures", World, figuresView, id))
	}
	if len(words) > 0 {
		under = append(under, leaves.Say{Words: words})
	}
	under = append(under, aside("The map shows where cacao grows, not where chocolate is made."))
	if len(l.See) > 0 {
		rows := leaves.Items{First: dateWide, Low: 54, Most: 84}
		for _, ref := range l.See[:min(shown, len(l.See))] {
			row := b.row(ref)
			row.Under = ""
			rows.Rows = append(rows.Rows, row)
		}
		under = append(under, bar("Moments and customs", figure(len(l.See))), rows)
		if len(l.See) > shown {
			out.Foot = append(out.Foot, way("All that is told", World, toldView, id))
		}
	}
	if len(kinds) > 0 {
		under = append(under, leaves.See{Title: "See also", Ways: kinds})
	}
	if len(left) == 0 {
		return both(out, flat(right, under)...), true
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: left}, {Share: 1.35, Blocks: flat(right, under)}}
	out.Tall = append([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: right}}}}, under...)
	return out, true
}

// labourHere are the ways from a country to the moments of slavery, forced labour, child labour and land that are
// told of it (FR-073).
func (b *Book) labourHere(l *lands.Land) (out []leaves.Button) {
	var seen []string
	for _, ref := range l.See {
		if sort, id := ref.Of(); sort == almanac.MomentSort {
			if k := b.Almanac.Moments.One(id).Kind; slices.Contains(labourKinds, k) && !slices.Contains(seen, k) {
				seen = append(seen, k)
				out = append(out, leaves.Button{Label: capital(k), Act: leaves.To(b.history.OfKind(k))})
			}
		}
	}
	return out
}

// harvested is a country's harvest of a year in words, with how FAO came by it where it is not official.
func harvested(l *lands.Land, year int) string {
	f := l.In(year).Harvest
	if f.Known && f.Flag != harvests.Official {
		return tonnes(f) + ", " + f.Flag.Said()
	}
	return tonnes(f)
}

// zoomed are the buttons that bring a country's map closer or take it further.
func zoomed(now, least int) (out []leaves.Button) {
	if now < closest {
		out = append(out, leaves.Button{Label: "Closer", Act: leaves.Turn(1, closerDial)})
	}
	if now > least {
		out = append(out, leaves.Button{Label: "Wider", Act: leaves.Turn(-1, closerDial)})
	}
	return out
}

// theCountry is the way back to the page of a country; its own name may have no room at the foot.
const theCountry = "The country"

// itsFigures is a country's harvest, area and yield, year by year, the last first.
func (b *Book) itsFigures(id string, from int) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil || l.Harvest == nil {
		return leaves.Leaf{}, false
	}
	const wide, tall = 13, 22
	years := l.Harvest.Years
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(years), each, from)
		table := leaves.Table{Heads: []string{"Year", "Tonnes", "Where it comes from", "Hectares", "kg per hectare"}, Shares: []float64{.5, .8, 1.4, .85, .95}, Low: 58, Most: 84}
		for i := of.From; i < of.To; i++ {
			y := years[len(years)-1-i]
			r := l.In(y)
			table.Rows = append(table.Rows, []string{figure(y), plain(r.Harvest), flagged(r.Harvest), plain(r.Area), plain(r.Yield)})
		}
		return []leaves.Block{table}
	}
	return leaves.Leaf{
		Title: l.Name + ": figures", Kind: compendium.Sourced, Credit: fao + ".", Middle: way(theCountry, World, countryView, id), Listing: leaves.Listing{Rows: len(years), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}, true
}

// itsMoments is a list of what is told of a country.
func (b *Book) itsMoments(id string, from int) (leaves.Leaf, bool) {
	l := b.Lands.One(id)
	if l == nil || len(l.See) == 0 {
		return leaves.Leaf{}, false
	}
	const wide, tall = 13, 13
	out := compendium.List{Title: l.Name + ": what is told", Credit: "Each is credited on its own page.", Wide: wide, Tall: tall, First: dateWide, Middle: way(theCountry, World, countryView, id)}
	for _, ref := range l.See {
		out.Rows = append(out.Rows, b.row(ref))
	}
	return out.Leaf(from), true
}

// units are what the charts of the harvests count in, the greatest first.
var units = []struct {
	name string
	of   float64
}{{"million tonnes", million}, {"thousand tonnes", 1e3}, {"tonnes", 1}}

// yearly is a series as a bar for each year, in the greatest unit of which there is one; a year that is not
// official is hatched.
func (b *Book) yearly(s *harvests.Series, hue string) (string, leaves.Drawing) {
	unit := units[len(units)-1]
	for _, u := range units {
		if slices.Max(s.Values) >= u.of {
			unit = u
			break
		}
	}
	years := make([]leaves.Year, len(s.Years))
	for i, y := range s.Years {
		years[i] = leaves.Year{Year: y, Value: s.Values[i] / unit.of, Estimate: harvests.Flag(s.Flags[i]) != harvests.Official}
	}
	return unit.name, leaves.Years(years, hue, b.Lands.First, b.Lands.Last, 1980, 2000)
}
