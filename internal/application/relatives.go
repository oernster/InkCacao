package application

import (
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/lands"
)

// podDrawn is a pod cut across with one bean cut along, its five parts by number; a tap on a part opens it (FR-031).
func (b *Book) podDrawn(r leaves.Room) []leaves.Mark {
	const beans, foot, px, most = 5, 14, 34, 230
	size := min(r.W*.155, r.H*.36)
	x, y := r.W*.36, r.H*.48
	out := []leaves.Mark{filled(lobed(x, y, size*1.12, .035), leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, 6), filled(lobed(x, y, size*.86, .03), white, 5)}
	bean := func(i int) (float64, float64, float64) {
		a := -math.Pi/2 + float64(i)*2*math.Pi/beans
		return x + size*.52*math.Cos(a), y + size*.52*math.Sin(a), a
	}
	for i := range beans {
		bx, by, a := bean(i)
		out = append(out, filled(oval(bx, by, size*.27, size*.2, a), sugarFill, 4), filled(oval(bx, by, size*.19, size*.125, a), leaves.Fill{Hue: leaves.Purple}, 4))
	}
	out = append(out, leaves.Disc{X: x, Y: y, R: size * .09, Fill: white, Edge: 4})
	pulpX, pulpY, turn := bean(4)
	beanX, beanY, _ := bean(3)
	wide := r.W * .1
	nx, ny, tall := r.W*.68, r.H*.48, min(r.H*.3, wide*1.7)
	out = append(out, filled(oval(nx, ny, wide, tall, 0), butterFill, 6), filled(oval(nx, ny, wide*.86, tall*.9, 0), leaves.Fill{Hue: leaves.Purple}, 4))
	for _, fold := range [][3][2]float64{
		{{nx - wide*.1, ny - tall*.8}, {nx + wide*.4, ny - tall*.4}, {nx - wide*.1, ny}}, {{nx - wide*.1, ny}, {nx - wide*.6, ny + tall*.4}, {nx + wide*.05, ny + tall*.75}},
		{{nx - wide*.6, ny - tall*.3}, {nx - wide*.2, ny - tall*.1}, {nx - wide*.1, ny - tall*.2}}, {{nx + wide*.7, ny + tall*.1}, {nx + wide*.3, ny + tall*.3}, {nx, ny + tall*.2}},
	} {
		out = append(out, leaves.Poly{At: bent(fold[0], fold[1], fold[2]), Edge: 6, Ink: leaves.White})
	}
	labels := []leaves.Label{
		{Words: parted[0].name, To: [2]float64{x - size*.9, y + size*.5}}, {Words: parted[1].name, To: [2]float64{pulpX + size*.235*math.Cos(turn), pulpY + size*.235*math.Sin(turn)}}, {Words: parted[2].name, To: [2]float64{beanX, beanY}},
		{Words: parted[3].name, Right: true, To: [2]float64{nx + wide*.66, ny - tall*.69}}, {Words: parted[4].name, Right: true, To: [2]float64{nx + wide*.5, ny - tall*.1}},
	}
	out = append(out, leaves.Text{Words: "the pod, cut across", X: x, Y: r.H - foot, Px: px, Anchor: leaves.Middle, Looks: leaves.Slanted}, leaves.Text{Words: "one bean, cut along", X: nx, Y: r.H - foot, Px: px, Anchor: leaves.Middle, Looks: leaves.Slanted})
	out = append(out, leaves.Named(r, labels, 40, r.H-70, most)...)
	const tap = 90
	for i, l := range labels {
		out = append(out, leaves.Tap{X: l.To[0] - tap/2, Y: l.To[1] - tap/2, W: tap, H: tap, Act: b.pages.Act(parted[i].ref)})
	}
	return out
}

// relatives is the species of the genus that a source tells of, with the ways to all of them (FR-034).
func (b *Book) relatives() leaves.Leaf {
	const itself = "cacao"
	told_ := b.Almanac.Of(species).Where(func(t *almanac.Thing) bool { return t.ID != itself && (len(t.Photographs) > 0 || len(t.Words) > 0) })
	cards := leaves.Grid{Low: 300, Px: 38}
	rows := leaves.Items{Low: 80, Most: 120}
	for _, t := range told_ {
		if len(t.Photographs) > 0 {
			card := leaves.Card{Name: t.Name, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(species + "/" + t.ID))}
			if t.Under != "" {
				card.Under = []string{t.Under}
			}
			cards.Cards = append(cards.Cards, card)
			continue
		}
		rows.Rows = append(rows.Rows, leaves.Item{Name: t.Name, Under: factOf(t, "Native from"), Act: b.pages.Act(told.Ref(species + "/" + t.ID))})
	}
	words := says(fmt.Sprintf("Kew accepts %d species of Theobroma. Cacao is one of them. These are the others that a source tells of.", len(b.all(species))))
	wide, tall := cards, cards
	wide.Across, tall.Across = 4, 2
	return leaves.Leaf{
		Title: "The relatives of cacao", Kind: compendium.Sourced, Credit: "Species: " + kew + ". Words: " + wiki + ". " + eachOwn, Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{words, wide, rows}}}, Tall: []leaves.Block{words, tall, rows},
		Foot: []leaves.Button{way(fmt.Sprintf("All %d species", len(b.all(species))), Plant, everyView, ""), way("On the map", Plant, wildView, ""), way("The genus", Plant, genusView, "theobroma")},
	}
}

func (b *Book) everySpecies(from int) leaves.Leaf {
	rows := b.pages.Rows(species, b.all(species))
	for i, t := range b.all(species) {
		rows[i].Under = factOf(t, "Native from")
	}
	return compendium.List{Title: fmt.Sprintf("Theobroma: %d species", len(rows)), Credit: "Species: " + kew + ".", Rows: rows, Wide: 14, Tall: 14, Middle: way("Relatives", Plant, relativesView, "")}.Leaf(from)
}

// tropics is the part of the world in which the species are wild.
var tropics = geography.Extent{West: -112, South: -24, East: -30, North: 25, Squeeze: 1, MostZoom: 1}

// The steps of the map of how many species are wild in a country, the most first.
var (
	kinSteps = []int{15, 8, 4, 1}
	kinFills = []leaves.Fill{{Hue: leaves.Purple}, {Hue: leaves.Red}, {Hue: leaves.Orange, Pattern: "up"}, {Hue: leaves.Yellow, Pattern: "dots"}}
)

const filledWhole = "A country is filled as a whole, also where Kew names only a part of it."

// wild is how many species are native to each country.
func (b *Book) wild() leaves.Leaf {
	many := map[string]int{}
	for _, r := range b.Ranges {
		for _, code := range r.Native {
			many[code]++
		}
	}
	fills, countries := map[string]leaves.Fill{}, make([]int, len(kinSteps))
	most, first := 0, ""
	for code, n := range many {
		s := slices.IndexFunc(kinSteps, func(least int) bool { return n >= least })
		fills[code] = kinFills[s]
		countries[s]++
		if n > most {
			most, first = n, code
		}
	}
	key := leaves.Key{}
	for i, least := range kinSteps {
		words := fmt.Sprintf("%d species or more", least)
		if i > 0 {
			words = fmt.Sprintf("%d to %d species", least, kinSteps[i-1]-1)
		}
		key.Rows = append(key.Rows, leaves.Keyed{Fill: kinFills[i], Words: words, End: figure(countries[i])})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: white, Words: "none is native"})
	words := []leaves.Block{key, says("The number after each step is how many countries stand in it.", filledWhole)}
	if l := b.Lands.One(first); l != nil {
		words = append(words, leaves.Facts{Rows: [][2]string{{"Most species: " + l.Name, figure(most)}}})
	}
	return beside(leaves.Leaf{Title: "Where the species are wild", Kind: compendium.Sourced, Credit: "Species: " + kew + ". " + outlines, Middle: way("Relatives", Plant, relativesView, ""), Foot: []leaves.Button{way("All species", Plant, everyView, "")}},
		1.6, []leaves.Block{leaves.Draw{What: b.atlas(tropics, fills, 2), Low: 600, Weight: 1}}, words)
}

// speciesPage is one with the map of where it is native (FR-034).
func (b *Book) speciesPage(id string) (leaves.Leaf, bool) {
	i := slices.IndexFunc(b.Ranges, func(r lands.Range) bool { return r.ID == id })
	return b.thing(species, id, b.all(species), func(_ *almanac.Thing, p *compendium.Page) {
		p.Credit = kew + ". " + outlines
		p.Shots = 1
		if i < 0 {
			return
		}
		native, brought := leaves.Fill{Hue: leaves.Green, Pattern: "grid"}, leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}
		fills := map[string]leaves.Fill{}
		key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: native, Words: "native"}}}
		of := tropics
		for _, code := range b.Ranges[i].Introduced {
			fills[code] = brought
			of = worldOf
		}
		if len(fills) > 0 {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: brought, Words: "brought there"})
		}
		for _, code := range b.Ranges[i].Native {
			fills[code] = native
		}
		p.More = []leaves.Block{leaves.Draw{What: b.atlas(of, fills, 2), Low: 150, Most: 760, Weight: 1}, key, aside(filledWhole)}
	})
}
