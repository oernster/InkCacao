package application

import (
	"fmt"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// fromYear and toYear are the years between which the front page marks the moments.
const fromYear, toYear = 1500, 2000

// Front is the chocolate of the day over the twelve subjects (FR-001, FR-019).
func (b *Book) Front() leaves.Front {
	ref, of := b.pages.Daily(b.today(), kind, product, sweet, drink, tool, custom)
	face := func(sort, id string) leaves.Drawing { return b.pages.Beside(b.one(sort, id).Photographs[0]) }
	fills, _ := b.filled(b.Lands.Last)
	for code := range fills {
		fills[code] = leaves.Fill{Hue: leaves.Green}
	}
	mini := func(r leaves.Room) []leaves.Mark {
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: worldOf, Of: b.Outlines, Fills: fills, Edge: 1}}
	}
	bar70 := compendium.Hundred([]compendium.Share{{Of: 70, Fill: black}, {Of: 30, Fill: sugarFill}})
	f := leaves.Front{Heading: "Chocolate of the day", Note: fmt.Sprintf("Green: countries that harvested cacao in %d, FAO. %s", b.Lands.Last, eachOwn)}
	if of != nil {
		room, _ := b.pages.Link(ref)
		f.Name, f.Under, f.Words, f.Picture, f.Link = of.Name, of.Under, of.Says(), b.pages.Face(of), room.Link
	}
	for i, d := range []struct {
		count string
		draw  leaves.Drawing
	}{
		{count(len(fills), "countries"), mini}, {b.many(species, "species"), b.pages.Beside(flowerShot)}, {b.many(step, "steps"), face(step, "s-dry")}, {count(len(b.all(kind))-len(b.Almanac.Group(kind, notByLaw)), "kinds"), face(kind, "dark")},
		{b.many(drink, "drinks"), face(drink, "hotchocolate")}, {"six forms", packedFat}, {"seven groups", compendium.Flask}, {count(len(b.Figures), "foods"), b.shape("theobromine")},
		{count(len(b.Almanac.Recipes.All()), "recipes"), face(sweet, "truffle")}, {count(len(b.Almanac.Moments.All()), "moments"), b.history.Ticks(fromYear, toYear)}, {"six experiments", bar70}, {"yours to write", leaves.Slip("tasted today", "berries, honey", "a clean snap")},
	} {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: d.count, Draw: d.draw})
	}
	return f
}

// packedFat are rows of bent molecules, the way a fat packs.
func packedFat(r leaves.Room) (out []leaves.Mark) {
	const across, bend, head = 7, 10, 9
	for i := range across {
		for k := range 2 {
			x := r.W * (.1 + .8*float64(i)/(across-1) + .05*float64(k))
			y := r.H * (.02 + .5*float64(k))
			out = append(out, leaves.Poly{At: [][2]float64{{x, y}, {x + bend, y + r.H*.1}, {x, y + r.H*.2}, {x + bend, y + r.H*.3}, {x, y + r.H*.42}}, Edge: 7},
				leaves.Disc{X: x, Y: y + r.H*.42*float64(1-k), R: head, Fill: butterFill, Edge: 3})
		}
	}
	return out
}
