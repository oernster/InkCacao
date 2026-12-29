package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"

	"inkcacao/internal/domain/lands"
)

// The two halves of the world with cacao, one over the other so that a country is large enough to see.
var (
	westOf = geography.Extent{West: -115, South: -32, East: 60, North: 32, Squeeze: 1, MostZoom: 1}
	eastOf = geography.Extent{West: 60, South: -26, East: 180, North: 30, Squeeze: 1, MostZoom: 1}
)

// source is a country with how many of the tastings are of its cacao.
type source struct {
	land *lands.Land
	many int
}

// sources are the countries that the tastings name, the most first, with how many tastings name none.
func (b *Book) sources() (out []source, unsaid int) {
	for _, e := range b.tastings() {
		land := b.grownIn(e)
		if land == nil {
			unsaid++
			continue
		}
		i := slices.IndexFunc(out, func(s source) bool { return s.land == land })
		if i < 0 {
			i, out = len(out), append(out, source{land: land})
		}
		out[i].many++
	}
	slices.SortStableFunc(out, func(x, y source) int { return cmp.Compare(y.many, x.many) })
	return out, unsaid
}

// whereFrom is the map of what the reader tasted.
func (b *Book) whereFrom(at leaves.Link) leaves.Leaf {
	const each = 4
	of, unsaid := b.sources()
	had, pale := leaves.Fill{Hue: leaves.Orange, Pattern: "up"}, leaves.Fill{Hue: leaves.Green}
	fills := map[string]leaves.Fill{}
	for _, r := range b.growers() {
		fills[r.Land.Code] = pale
	}
	part := leaves.PartOf(len(of), each, at.From)
	lines := leaves.Lines{Title: "Tasted so far", Low: 80}
	for i, s := range of {
		fills[s.land.Code] = had
		if i >= part.From && i < part.To {
			lines.Rows = append(lines.Rows, leaves.Asked{Label: s.land.Name, Value: diary.Count(s.many, "tasting", "tastings"), Act: leaves.To(leaves.At(World, countryView, s.land.Code))})
		}
	}
	key := leaves.Key{Rows: []leaves.Keyed{
		{Fill: had, Words: "you tasted its chocolate", End: figure(len(of))}, {Fill: pale, Words: "grew cacao in " + figure(b.Lands.Last) + ", not tasted yet", End: figure(len(fills) - len(of))},
	}}
	list := []leaves.Block{lines}
	switch {
	case len(of) == 0:
		list = []leaves.Block{bar(lines.Title, ""), says("No tasting names a country yet. Tap Origin on the page of one.")}
	case unsaid > 0:
		list = append(list, says(diary.Count(unsaid, "tasting does", "tastings do")+" not say where the cacao grew."))
	}
	list = append(list, b.pages.See("See also", "page/harvests", "page/world")...)
	west, east := b.atlas(westOf, fills, 2), b.atlas(eastOf, fills, 2)
	out := b.mine.Leaf("Where from", "Countries that grow it: "+fao+". "+outlines, leaves.Button{}, b.goes("Not tasted yet", untriedView, ""), b.begins("New tasting", MyTasting))
	out.Listing = leaves.Listing{Rows: len(of), Wide: each, Tall: each}
	out.Wide = []leaves.Column{{Share: 2.2, Blocks: []leaves.Block{leaves.Draw{What: west, Low: 470, Weight: 4}, leaves.Draw{What: east, Low: 440, Weight: 3}, key}}, {Share: 1, Blocks: list}}
	out.Tall = flat([]leaves.Block{leaves.Draw{What: west, Low: 460, Weight: 2}, leaves.Draw{What: east, Low: 350, Weight: 1}, key}, list)
	return out
}

// untried are the countries that grow cacao and that no tasting names.
func (b *Book) untried(at leaves.Link) leaves.Leaf {
	of, _ := b.sources()
	var rows []leaves.Item
	for _, r := range b.growers() {
		if !slices.ContainsFunc(of, func(s source) bool { return s.land == r.Land }) {
			rows = append(rows, leaves.Item{Name: r.Land.Name, End: tonnes(r.Harvest), Act: leaves.To(leaves.At(World, countryView, r.Land.Code))})
		}
	}
	return compendium.List{Title: "Not tasted yet", Credit: "Harvests of " + figure(b.Lands.Last) + ": " + fao + ".", Rows: rows, Middle: b.goes("Where from", whereView, "")}.Leaf(at.From)
}
