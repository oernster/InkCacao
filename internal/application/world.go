package application

import (
	"fmt"
	"math"
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/lands"
)

// The views of World.
const (
	listView       = "list"
	yearsView      = "years"
	harvestsView   = "harvests"
	wholeView      = "whole"
	countryView    = "country"
	figuresView    = "figures"
	toldView       = "told"
	placeView      = "place"
	placesView     = "places"
	protectedView  = "protected"
	protectedsView = "protected-names"
)

// The dials of World: the year of the harvests, what the countries are sorted by and how close a map is.
const (
	yearDial   = "world.year"
	sortDial   = "world.sort"
	closerDial = "world.closer"
)

// closest is how many times a country's map is doubled in size at the most; wider how many times it is halved.
const closest, wider = 2, 1

const (
	million = 1e6
	places  = "Words: " + wiki + ", with papers and public records."
)

// The parts of the world the maps show: all of it with cacao, then the west and the middle of Africa, which are
// drawn closer in the portrait layout.
var (
	worldOf  = geography.Extent{West: -120, South: -32, East: 175, North: 40, Squeeze: 1, MostZoom: 1}
	africaOf = geography.Extent{West: -19, South: -11, East: 36, North: 15, Squeeze: 1, MostZoom: 1}
)

// The fills and the words of the five steps of a harvest, the greatest first.
var (
	stepFills = []leaves.Fill{{Hue: leaves.Purple}, {Hue: leaves.Red}, {Hue: leaves.Orange, Pattern: "up"}, {Hue: leaves.Yellow, Pattern: "dots"}, {Hue: leaves.Green, Pattern: "grid"}}
	stepWords = []string{"1,000,000 t and more", "300,000 to 1,000,000 t", "100,000 to 300,000 t", "10,000 to 100,000 t", "less than 10,000 t"}
)

func (b *Book) worldRack(r dials.Rack) {
	first, last := b.Lands.First, b.Lands.Last
	r[yearDial] = dials.Dial{Least: first, First: last, Most: last, Per: 1, Taps: [][2]int{{last, 1}}}
	r[sortDial] = upTo(int(lands.ByName))
	r[closerDial] = dials.Dial{Least: -wider, Most: closest, Per: 1, Taps: [][2]int{{closest, 1}}}
}

func (b *Book) world(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.harvestMap(d), true
	case listView:
		return b.byCountry(at.From, d), true
	case yearsView:
		return b.years(d), true
	case harvestsView:
		return b.sixGrowers(), true
	case wholeView:
		return b.wholeWorld(), true
	case countryView:
		return b.country(at.ID, d)
	case figuresView:
		return b.itsFigures(at.ID, at.From)
	case toldView:
		return b.itsMoments(at.ID, at.From)
	case placeView:
		return b.place(at.ID)
	case placesView:
		rows := b.pages.Rows(place, b.all(place))
		for i, t := range b.all(place) {
			rows[i].End = b.Lands.One(t.Group).Name
		}
		return compendium.List{Title: "Places where cacao grows", Credit: places, Rows: rows, Middle: back(World)}.Leaf(at.From), true
	case protectedView:
		return b.thing(protected, at.ID, b.all(protected), nil)
	case protectedsView:
		return compendium.List{Title: "Protected names", Credit: "Registers of the European Union, CC BY 4.0; of the United Kingdom, Open Government Licence v3.0.", Rows: b.pages.Rows(protected, b.all(protected)), Middle: back(World)}.Leaf(at.From), true
	}
	return leaves.Leaf{}, false
}

// tonnes is a harvest in words.
func tonnes(f lands.Figure) string {
	if !f.Known {
		return notKnown
	}
	return plain(f) + " t"
}

// filled is the fill of each country by what it harvested in a year, with how many are in each step.
func (b *Book) filled(year int) (map[string]leaves.Fill, []int) {
	fills, many := map[string]leaves.Fill{}, make([]int, len(lands.Steps))
	for _, r := range b.Lands.Grown(year, lands.ByHarvest) {
		s := lands.Step(r.Harvest.Value)
		fills[r.Land.Code] = stepFills[s]
		many[s]++
	}
	return fills, many
}

// atlas is a map with a fill for each country and a tap on it that opens its page.
func (b *Book) atlas(of geography.Extent, fills map[string]leaves.Fill, edge float64) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		acts := map[string]leaves.Act{}
		for code := range fills {
			if b.Lands.One(code) != nil {
				acts[code] = leaves.To(leaves.At(World, countryView, code))
			}
		}
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, Of: b.Outlines, Fills: fills, Acts: acts, Edge: edge}}
	}
}

// harvestMap is the page World opens on: who harvests how much in a year (FR-022, FR-023).
func (b *Book) harvestMap(d leaves.Reckoner) leaves.Leaf {
	year := d.At(yearDial)
	fills, many := b.filled(year)
	key := leaves.Key{}
	for i, fill := range stepFills {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: fill, Words: stepWords[i], End: figure(many[i])})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: leaves.White}, Words: "no harvest or not known"})
	grown := b.Lands.Grown(year, lands.ByHarvest)
	facts := leaves.Facts{Rows: [][2]string{{"The world", tonnes(b.Lands.World().In(year).Harvest)}}}
	for i, order := range []string{"First", "Second"} {
		facts.Rows = append(facts.Rows, [2]string{order + ": " + grown[i].Land.Name, tonnes(grown[i].Harvest)})
	}
	under := []leaves.Block{
		leaves.Split{Parts: []leaves.Column{{Share: 1.05, Blocks: []leaves.Block{key}}, {Share: 1, Blocks: []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(yearDial, "Year", asYear)}}}, facts}}}},
		says("The map shows where cacao is harvested, not where chocolate is made. The number after each step is how many countries stand in it. A tap on a country opens it."),
	}
	whole, closer := b.atlas(worldOf, fills, 1), b.atlas(africaOf, fills, 2)
	return leaves.Leaf{
		Title: "World", Kind: compendium.Sourced, Credit: fmt.Sprintf("Harvest of cacao beans in %d: %s. %s", year, fao, outlines),
		Wide: []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{leaves.Draw{What: whole, Low: 480, Weight: 5}}, under...)}},
		Tall: append([]leaves.Block{leaves.Draw{What: whole, Low: 420, Most: 560}, bar("Closer: West and Central Africa", ""), leaves.Draw{What: closer, Low: 300, Weight: 1, Most: 520}}, under...),
		Foot: []leaves.Button{way("Countries as a list", World, listView, ""), way(fmt.Sprintf("Harvests since %d", b.Lands.First), World, harvestsView, ""), way("Protected names", World, protectedsView, ""), way("Places", World, placesView, "")},
	}
}

func asYear(v float64) string { return strconv.Itoa(int(v)) }

// sorts are the ways to sort the countries (FR-024).
var sorts = []string{"tonnes", "hectares", "kg per hectare", "name"}

// flagged is how FAO came by a figure.
func flagged(f lands.Figure) string {
	if f.Flag == harvests.Official {
		return "official"
	}
	return f.Flag.Said()
}

// plain is a figure as a page writes it: a large one to the whole, for FAO's hundredths of a tonne tell nothing.
func plain(f lands.Figure) string {
	const large = 1000
	if !f.Known {
		return notKnown
	}
	if f.Value >= large {
		return leaves.Exact(math.Round(f.Value))
	}
	return leaves.Exact(f.Value)
}

// byCountry is every country with its harvest, its area, its yield and where the harvest comes from (FR-024).
func (b *Book) byCountry(from int, d leaves.Reckoner) leaves.Leaf {
	const wide, tall = 11, 17
	year, by := d.At(yearDial), d.At(sortDial)
	grown := b.Lands.Grown(year, lands.By(by))
	official := 0
	for _, r := range grown {
		if r.Harvest.Flag == harvests.Official {
			official++
		}
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(grown), each, from)
		table := leaves.Table{Heads: []string{"Country", "Tonnes", "Where it comes from", "Hectares", "kg per hectare"}, Shares: []float64{1.15, .95, 1.25, .85, .9}, Low: 60, Most: 88}
		for _, r := range grown[of.From:of.To] {
			table.Rows = append(table.Rows, []string{r.Land.Name, plain(r.Harvest), flagged(r.Harvest), plain(r.Area), plain(r.Yield)})
			table.Acts = append(table.Acts, leaves.To(leaves.At(World, countryView, r.Land.Code)))
		}
		return []leaves.Block{bar(fmt.Sprintf("Harvest of %d, by %s", year, sorts[by]), count(len(grown), "countries")), table,
			says(fmt.Sprintf("%d of the %d harvests are official figures; the others were estimated, worked out or taken from another body.", official, len(grown)))}
	}
	next := (by + 1) % len(sorts)
	return leaves.Leaf{
		Title: "Countries", Kind: compendium.Sourced, Credit: fao + ".", Middle: back(World), Listing: leaves.Listing{Rows: len(grown), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
		Foot: []leaves.Button{chosen("Sort by "+sorts[next], sortDial, next), way("Year: "+figure(year), World, yearsView, "")},
	}
}

// years is a page to choose the year of the harvests from (FR-023).
func (b *Book) years(d leaves.Reckoner) leaves.Leaf {
	const across = 8
	grid := leaves.Grid{Across: across, Low: 80, Most: 130, Px: 44}
	for y := b.Lands.First; y <= b.Lands.Last; y++ {
		grid.Cards = append(grid.Cards, leaves.Card{Name: figure(y), Act: leaves.To(leaves.At(World, listView, ""), leaves.Preset{Dial: yearDial, To: y})})
	}
	return both(leaves.Leaf{Title: "Choose a year", Kind: compendium.Sourced, Credit: fao + ".", Middle: way("Countries", World, listView, "")}, bar("Harvests by year", "now "+figure(d.At(yearDial))), grid)
}

// grower is a country of the chart of the greatest with its line.
type grower struct {
	code, hue string
	shape     leaves.Shape
}

var six = []grower{{"CI", leaves.Red, leaves.Round}, {"GH", leaves.Yellow, leaves.Square}, {"ID", leaves.Green, leaves.Up}, {"EC", leaves.Blue, leaves.Diamond}, {"NG", leaves.Purple, leaves.Down}, {"BR", leaves.Orange, leaves.Round}}

// changed is the year in which the lead changed.
const changed = 1977

// lined is a line in a hue with a black edge.
func lined(at [][2]float64, hue string) []leaves.Mark {
	const edge, within = 11, 6
	return []leaves.Mark{leaves.Poly{At: at, Edge: edge}, leaves.Poly{At: at, Edge: within, Ink: hue}}
}

// sixGrowers is the harvests of the greatest since FAO counts them (FR-023).
func (b *Book) sixGrowers() leaves.Leaf {
	const top, every, first = 2.5, 8, 4
	from, to := b.Lands.First, b.Lands.Last
	axes := leaves.Axes{X: [2]float64{float64(from), float64(to + 1)}, Y: [2]float64{0, top}, XTicks: []float64{float64(from), 1970, 1980, 1990, 2000, 2010, float64(to)}, YTicks: leaves.Ticks(top, 5), YName: "Millions of tonnes in a year", SayX: asYear}
	chart := leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for _, g := range six {
			var at [][2]float64
			var dots []leaves.Mark
			s := b.Lands.One(g.code).Harvest
			for i, y := range s.Years {
				p := c.At(float64(y), s.Values[i]/million)
				at = append(at, p)
				if i%every == first {
					dots = append(dots, leaves.Dot(p[0], p[1], g.shape, g.hue, 11)...)
				}
			}
			out = append(append(out, lined(at, g.hue)...), dots...)
		}
		low, high := c.At(changed, 0), c.At(changed, 1.75)
		return append(out, leaves.Poly{At: [][2]float64{low, high}, Edge: 4, Dash: [2]float64{12, 9}}, leaves.Text{Words: figure(changed), X: high[0], Y: high[1] - 16, Px: 34, Anchor: leaves.Middle, Looks: leaves.Bold, Halo: true})
	})
	left := []leaves.Block{bar(fmt.Sprintf("Six growers, %d to %d", from, to), ""), leaves.Draw{What: chart, Low: 520, Weight: 4}, leaves.Draw{What: b.sixNamed, Low: 116, Most: 116}}
	facts := leaves.Facts{}
	for _, y := range []int{changed - 1, changed} {
		for _, g := range six[:2] {
			l := b.Lands.One(g.code)
			facts.Rows = append(facts.Rows, [2]string{fmt.Sprintf("%s, %d", l.Name, y), tonnes(l.In(y).Harvest)})
		}
	}
	right := []leaves.Block{
		leaves.Name{Name: figure(changed), Under: "the year the lead changed"}, facts, says(b.lead()),
		says("The figures are FAO's own rows for each country. Some of the later ones are estimates or come from another body."),
	}
	refs := make([]told.Ref, len(six))
	for i, g := range six {
		refs[i] = told.Ref(country + "/" + g.code)
	}
	return beside(leaves.Leaf{
		Title: fmt.Sprintf("Harvests since %d", from), Kind: compendium.Sourced, Credit: fao + ".", Middle: back(World),
		Foot: []leaves.Button{way("The world", World, wholeView, ""), way("Choose a country", World, listView, "")},
	}, 1.9, left, append(right, b.pages.See("Look at one", refs...)...))
}

// lead says who led and since when, held to the harvests themselves.
func (b *Book) lead() string {
	for y := b.Lands.First; y <= b.Lands.Last; y++ {
		leads := six[1].code
		if y >= changed {
			leads = six[0].code
		}
		if b.Lands.Grown(y, lands.ByHarvest)[0].Land.Code != leads {
			return "The two changed places."
		}
	}
	old, now := b.Lands.One(six[1].code).Name, b.Lands.One(six[0].code).Name
	return fmt.Sprintf("%s led in every year from %d to %d. %s passed it in %d and has led in every year since.", old, b.Lands.First, changed-1, now, changed)
}

// sixNamed is the key of the chart, each line with its name.
func (b *Book) sixNamed(r leaves.Room) (out []leaves.Mark) {
	const across, down, first, long, px, gap = 3, 58, 30, 70, 36, 84
	each := r.W / across
	for i, g := range six {
		x, y := each*float64(i%across), float64(first+down*(i/across))
		out = append(out, lined([][2]float64{{x, y}, {x + long, y}}, g.hue)...)
		out = append(append(out, leaves.Dot(x+long/2, y, g.shape, g.hue, 12)...), leaves.Text{Words: b.Lands.One(g.code).Name, X: x + gap, Y: y + 12, Px: px, Room: each - gap - 6, Least: 30})
	}
	return out
}

const hatched = "A hatched bar is a figure that is not official."

// wholeWorld is FAO's own sum by year; it is never one of the app's (FR-027).
func (b *Book) wholeWorld() leaves.Leaf {
	unit, drawing := b.yearly(b.Lands.World().Harvest, leaves.Orange)
	return both(leaves.Leaf{Title: "The world's harvest", Kind: compendium.Sourced, Credit: fao + ".", Middle: way("Harvests", World, harvestsView, "")},
		bar("Cacao beans, the whole world, "+unit, ""), leaves.Draw{What: drawing, Low: 500, Weight: 1}, says("This is FAO's own row for the world. InkCacao adds nothing up, so no country is counted twice.", hatched))
}

// place is the page of a place where cacao grows, with its map.
func (b *Book) place(id string) (leaves.Leaf, bool) {
	return b.thing(place, id, b.all(place), func(t *almanac.Thing, p *compendium.Page) {
		for _, dot := range b.Dots {
			if dot.ID == id {
				p.More = append(p.More, leaves.Draw{What: b.mapped(b.Lands.One(dot.Code), []lands.Dot{dot}, 0), Low: 360, Most: 800, Weight: 1}, aside("1: "+t.Name+"."))
			}
		}
		p.Credit = outlines
	})
}
