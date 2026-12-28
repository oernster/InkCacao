package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Drinks.
const (
	drinkView = "drink"
	oldView   = "old"
	newView   = "new"
	hotView   = "hot"
	coldView  = "cold"
	fromView  = "by-country"
)

// The groups of the drinks.
const (
	beforeBar = "From before the bar"
	since     = "Since"
)

func (b *Book) drinks(at leaves.Link) (leaves.Leaf, bool) {
	served := func(how string) []*almanac.Thing {
		return b.Almanac.Of(drink).Where(func(t *almanac.Thing) bool { return factOf(t, "Served") == how })
	}
	switch at.View {
	case "":
		return b.oldAndNew(), true
	case drinkView:
		return b.drink(at.ID)
	case oldView:
		return b.list(beforeBar, drink, b.Almanac.Group(drink, beforeBar), at.From, back(Drinks)), true
	case newView:
		return b.list("Since the bar", drink, b.Almanac.Group(drink, since), at.From, back(Drinks)), true
	case hotView:
		return b.list("Served hot", drink, served("hot"), at.From, back(Drinks)), true
	case coldView:
		return b.list("Served cold", drink, served("cold"), at.From, back(Drinks)), true
	case fromView:
		return b.byLand(at.From), true
	}
	return leaves.Leaf{}, false
}

// oldAndNew is the page Drinks opens on (FR-046).
func (b *Book) oldAndNew() leaves.Leaf {
	group := func(name string, most, across int) []leaves.Block {
		all := b.Almanac.Group(drink, name)
		return []leaves.Block{bar(name, count(len(all), "drinks")), leaves.Grid{Across: across, Gap: 12, Px: 36, Low: 230, Cards: b.pages.Cards(drink, all, most)}}
	}
	const few, many = 6, 9
	return leaves.Leaf{
		Title: "Drinks", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: group(beforeBar, few, 2)}, {Share: 1.5, Blocks: group(since, many, 3)}}, Tall: flat(group(beforeBar, few, 3), group(since, many, 3)),
		Foot: []leaves.Button{way("Old", Drinks, oldView, ""), way("New", Drinks, newView, ""), way("Hot", Drinks, hotView, ""), way("Cold", Drinks, coldView, ""), way("By country", Drinks, fromView, "")},
	}
}

// drink is the page of one, with its recipes or that none is known (FR-046, FR-005).
func (b *Book) drink(id string) (leaves.Leaf, bool) {
	return b.thing(drink, id, b.all(drink), func(_ *almanac.Thing, p *compendium.Page) {
		p.Shots = 1
		p.More = b.made(told.Ref(drink+"/"+id), recipesShown)
		if len(p.More) == 0 {
			p.Facts = append(p.Facts, [2]string{"Recipe", notKnown})
		}
	})
}

// byLand is the drinks by the country they are from; those of none a source names stand last.
func (b *Book) byLand(from int) leaves.Leaf {
	const last = "\uffff"
	all := b.all(drink)
	slices.SortStableFunc(all, func(a, z *almanac.Thing) int {
		return cmp.Compare(cmp.Or(factOf(a, "From"), last), cmp.Or(factOf(z, "From"), last))
	})
	rows := b.pages.Rows(drink, all)
	for i, t := range all {
		rows[i].Under = cmp.Or(factOf(t, "From"), notGiven)
	}
	return compendium.List{Title: "Drinks by country", Credit: "Words: " + wiki + ". " + eachOwn, Rows: rows, Wide: 14, Tall: 14, Middle: back(Drinks), Foot: []leaves.Button{way("Customs", History, customsView, "")}}.Leaf(from)
}
