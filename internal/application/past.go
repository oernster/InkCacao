package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of History that are this app's own.
const (
	firstView   = "first"
	labourView  = "labour"
	customView  = "custom"
	customsView = "customs"
)

// labourKinds are the sorts of moments that tell what cacao cost those who grew it (FR-073).
var labourKinds = []string{"slavery", "forced labour", "child labour", "land"}

// told is the line of time with the pages behind it (FR-071, FR-072, FR-074, FR-075).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + ", with old books and patents. Each moment is credited on its own page.",
		Pace: dates.Pace{{From: -3500, To: 1500, Step: 1000, Share: 22}, {From: 1500, To: 1800, Step: 50, Share: 28}, {From: 1800, To: 2030, Step: 50, Share: 50}},
		Regions: []compendium.Region{
			{Name: "Europe", Of: "Europe"}, {Name: "North America", Of: "North America"}, {Name: "Africa", Of: "Africa"}, {Name: "South America", Of: "South America"}, {Name: "Oceania", Of: "Oceania"}, {Name: "Asia", Of: "Asia"},
		},
		Ways: []told.Ref{"page/first", "page/labour", "page/patents", "page/customs"},
	}
}

func (b *Book) past(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case firstView:
		return b.first(), true
	case labourView:
		return b.labour(at.From), true
	case customsView:
		l := compendium.List{Title: "Customs", Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(custom, b.all(custom)), Wide: 12, Tall: 12, Middle: back(History), Foot: []leaves.Button{way("Drinks by country", Drinks, fromView, "")}}
		for i, t := range b.all(custom) {
			l.Rows[i].Line = factOf(t, "Country")
		}
		return l.Leaf(at.From), true
	case customView:
		return b.thing(custom, at.ID, b.all(custom), func(_ *almanac.Thing, p *compendium.Page) { p.Shots = 1 })
	}
	return b.history.Leaf(at)
}

// claims are the firsts that are told as settled and are not: what it is, the year, why it is doubted.
var claims = [][]string{
	{"The cocoa press", "1828", "One source gives the patent to the father, Casparus; another names his son Coenraad."},
	{"The first solid bar", "1847", "Only \"often considered\" the first and only in Britain; Menier sold a tablet in 1836."},
	{"Milk chocolate", "1875", "Sources give 1857, 1875 and 1876, all for Daniel Peter."},
	{"The conche", "1879", "One source says the machine came from an Italian maker, Bozelli, early in the 1800s."},
}

// first is who is said to have been first and what speaks against it (FR-072, FR-074).
func (b *Book) first() leaves.Leaf {
	table := leaves.Table{Heads: []string{"The claim", "Year", "Why it is doubted"}, Rows: claims, Shares: []float64{1, .5, 2.2}, Px: 36, Low: 110, Most: 170}
	blocks := flat([]leaves.Block{says("Many firsts of chocolate are told as settled. These are not. Each stands here with what speaks against it."), table},
		b.pages.See("Look at one", "moment/van-houtens-press", "moment/frys-solid-bar", "moment/milk-chocolate", "moment/lindts-conche", "person/van-houten", "person/peter", "person/lindt"))
	out := both(leaves.Leaf{
		Title: "Who was first?", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Every claim leads to its own page with its sources.", Middle: back(History),
		Foot: []leaves.Button{way("People", History, compendium.PeopleView, ""), way("Patents", History, compendium.PatentsView, "")},
	}, blocks...)
	faces := leaves.Split{Weight: 1}
	var portraits []string
	for _, id := range []string{"van-houten", "peter", "lindt"} {
		face := b.Almanac.People.One(id).Photographs[0]
		portraits = append(portraits, face)
		faces.Parts = append(faces.Parts, leaves.Column{Share: 1, Blocks: b.pages.Shot(face, 300, 0, 1)})
	}
	out.Tall = append(slices.Clone(blocks), faces)
	out.Credit = "Words: " + wiki + ". " + b.pages.Credit(nil, portraits...)
	return out
}

// labour is every moment of those four sorts in one list; each sort can be chosen on its own (FR-073).
func (b *Book) labour(from int) leaves.Leaf {
	l := compendium.List{Title: "Labour, slavery and land", Credit: "Each moment is credited on its own page.", Wide: 11, Tall: 13, First: dateWide, Middle: back(History)}
	for _, k := range labourKinds {
		l.Foot = append(l.Foot, leaves.Button{Label: capital(k), Act: leaves.To(b.history.OfKind(k))})
	}
	for _, m := range b.Almanac.Moments.Where(func(m *almanac.Moment) bool { return slices.Contains(labourKinds, m.Kind) }) {
		row := b.row(told.Ref(almanac.MomentSort + "/" + m.ID))
		row.BeforeUnder = m.Kind
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}
