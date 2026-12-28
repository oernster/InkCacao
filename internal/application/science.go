package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Science.
const (
	groupView     = "group"
	principleView = "principle"
	moleculeView  = "molecule"
	moleculesView = "molecules"
	studyView     = "study"
	studiesView   = "studies"
	tableView     = "table"
	flowView      = "flow"
	oneFlowView   = "one-flow"
	aromaView     = "aroma"
	beansView     = "beans"
	smellsView    = "smells"
)

// groups are the seven of the principles; the data has them by their numbers (FR-056).
var groups = []struct{ name, under string }{
	{"What is in the bean", "fat, bitterness, colour"}, {"Fermenting", "warmth and acid"}, {"Roasting", "browning and aroma"}, {"Flow", "why chocolate waits, then runs"},
	{"Taste and aroma", "28 compounds, five beans"}, {"The bar in the mouth", "melting, snap, grain"}, {"Keeping", "warmth, damp, bloom"},
}

func (b *Book) science(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.sevenGroups(), true
	case groupView:
		for i, g := range groups {
			if figure(i+1) == at.ID {
				return compendium.List{Title: g.name, Credit: "Words: " + wiki + ", with papers.", Rows: b.pages.Rows(principle, b.Almanac.Group(principle, at.ID)), Middle: back(Science), Wide: 6, Tall: 6}.Leaf(at.From), true
			}
		}
	case principleView:
		return b.principle(at.ID)
	case moleculesView:
		return b.moleculeList(at.From), true
	case moleculeView:
		return b.molecule(at.ID)
	case studiesView:
		return b.studies(at.From), true
	case studyView:
		return b.study(at.ID)
	case tableView:
		if t := b.table(at.ID); t != nil {
			return b.tabled(at.ID, at.From, way("The study", Science, studyView, t.Study))
		}
	case flowView:
		return b.fiveFlow(d), true
	case oneFlowView:
		return b.oneFlows(d), true
	case aromaView:
		return b.aroma(d), true
	case beansView:
		return b.beanByBean(at.From), true
	case smellsView:
		return b.tabled("smells", at.From, way("Aroma", Science, aromaView, ""))
	}
	return leaves.Leaf{}, false
}

// sevenGroups is the page Science opens on.
func (b *Book) sevenGroups() leaves.Leaf {
	rows := leaves.Items{First: 70, Low: 100, Most: 150}
	for i, g := range groups {
		n := figure(i + 1)
		rows.Rows = append(rows.Rows, leaves.Item{Before: n, Name: g.name, Under: g.under, End: figure(len(b.Almanac.Group(principle, n))), Act: leaves.To(leaves.At(Science, groupView, n))})
	}
	right := flat([]leaves.Block{bar("Molecules", figure(len(b.all(molecule)))), leaves.Draw{What: b.shape("theobromine"), Low: 300, Weight: 1}, says("Theobromine: named after the tree, with no bromine in it.")},
		b.pages.See("Look at one", "molecule/theobromine", "molecule/vanillin", "molecule/linalool", "molecule/stearic-acid", "molecule/sucrose", "molecule/acetic-acid"))
	out := beside(leaves.Leaf{Title: "Science", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". Molecules: " + pubchem + ". Each paper is named on its own page."}, 1.25, []leaves.Block{bar("Seven groups", ""), rows}, right)
	out.Foot = []leaves.Button{way("Molecules", Science, moleculesView, ""), way("Studies", Science, studiesView, "")}
	return out
}

// principle is the page of one with its drawing or its formula and the way to what shows it (FR-057).
func (b *Book) principle(id string) (leaves.Leaf, bool) {
	out, has := b.thing(principle, id, b.all(principle), func(t *almanac.Thing, p *compendium.Page) {
		if i := slices.IndexFunc(groups, func(g struct{ name, under string }) bool { return figure(slices.Index(groups, g)+1) == t.Group }); i >= 0 {
			p.Facts = append(p.Facts, [2]string{"Group", groups[i].name})
		}
		switch id {
		case "percentage":
			p.Kind, p.Credit = compendium.WorkedOut, compendium.OnTheTablet
			p.First = []leaves.Block{says("A percentage on a bar is the share of it that comes from the bean: the mass, the butter added to it and any cocoa powder. The rest is mostly sugar.")}
			p.More = []leaves.Block{bar("Its formula", ""), says("Cocoa % = 100 × (mass + butter + powder) ÷ everything that goes in"), says("Two bars of one percentage can differ: one may hold more butter, the other more of what is not fat.")}
			p.Foot = []leaves.Button{way("Try it", Laboratory, percentView, "")}
		case "yield-stress":
			p.Kind = compendium.Schematic
			p.Credit = drawn
			p.Foot = []leaves.Button{way("Five chocolates, measured", Science, flowView, "")}
		case "bloom":
			p.Foot = []leaves.Button{way("Under the microscope", Crystals, microscopeView, "")}
		}
	})
	if id == "yield-stress" { // the drawing stands beside what is told
		out = beside(out, 1, []leaves.Block{bar("Grains in fat", ""), leaves.Draw{What: grains, Low: 300, Most: 620, Weight: 1}, leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: butterFill, Words: "cocoa butter"}, {Fill: white, Words: "sugar"}, {Fill: chocoFill, Words: "cocoa"}}},
			says("Chocolate on a spoon stays put until it is pushed hard enough. That push is its yield stress."), aside("The grains are not to scale.")}, out.Tall)
	}
	return out, has
}

// grains are sugar and cocoa in fat, at rest and pushed.
func grains(r leaves.Room) (out []leaves.Mark) {
	const gap, foot, across, down, px, least = 40, 56, 5, 3, 34, 30
	half, high := (r.W-gap)/2, r.H-foot
	size := min(half/13, high/9)
	for k, words := range []string{"at rest: the grains touch", "pushed: they part and it runs"} {
		left := float64(k) * (half + gap)
		out = append(out, leaves.Box(left, 0, half, high, butterFill, 5))
		for n := range across * down {
			i, j := n/down, n%down
			odd := float64(j % 2)
			x, y := left+half/2+float64(i-2)*1.8*size+odd*.9*size, high/2+float64(j-1)*1.6*size
			if k > 0 {
				x, y = left+half*(.12+.19*float64(i))+18*odd-6, high*(.2+.3*float64(j))
			}
			if n%2 > 0 {
				out = append(out, leaves.Disc{X: x, Y: y, R: size * .95, Fill: chocoFill, Edge: 4})
				continue
			}
			out = append(out, leaves.Box(x-size*.8, y-size*.8, 1.6*size, 1.6*size, white, 4))
		}
		out = append(out, leaves.Text{Words: words, X: left + half/2, Y: r.H - 12, Px: px, Anchor: leaves.Middle, Room: half, Least: least})
	}
	return out
}

// studies are the papers the measurements are from.
func (b *Book) studies(from int) leaves.Leaf {
	const wide, tall, lines = 7, 10, 4
	all := b.all(study)
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(all), each, from)
		rows := leaves.Items{Lines: lines, Low: 90, Most: 170}
		for _, t := range all[of.From:of.To] {
			rows.Rows = append(rows.Rows, leaves.Item{Name: t.Name, Under: b.paper(t.ID), Act: b.pages.Act(told.Ref(study + "/" + t.ID))})
		}
		return []leaves.Block{rows}
	}
	return leaves.Leaf{
		Title: "Studies", Kind: compendium.Sourced, Credit: "Each paper with its own terms, named on its page.", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}
}

// study is the page of a paper: where it stood and what of it is held here.
func (b *Book) study(id string) (leaves.Leaf, bool) {
	return b.thing(study, id, b.all(study), func(t *almanac.Thing, p *compendium.Page) {
		p.Title = b.paper(id)
		rows := leaves.Items{Low: 74, Most: 100}
		add := func(name string, act leaves.Act) { rows.Rows = append(rows.Rows, leaves.Item{Name: name, Act: act}) }
		for _, h := range b.tables(id) {
			add(h.Name, leaves.To(leaves.At(Science, tableView, h.ID)))
		}
		for i, r := range b.Sets.Runs {
			if r.Study == id {
				add(r.Name, leaves.To(leaves.At(Pod, heapView, ""), leaves.Preset{Dial: runDial, To: i}))
			}
		}
		for i, f := range b.Sets.Fats {
			if f.Study == id {
				add(f.Name, leaves.To(leaves.At(Crystals, fatView, ""), leaves.Preset{Dial: fatDial, To: i}))
			}
		}
		switch id {
		case tempered:
			add("How five chocolates flow", leaves.To(leaves.At(Science, flowView, "")))
			add("Tempering, step by step", leaves.To(leaves.At(Crystals, temperingView, "")))
		case fiveBeans:
			add("Aroma of five beans", leaves.To(leaves.At(Science, aromaView, "")))
		case brazilBars:
			add("Forty-five bars, measured", leaves.To(leaves.At(Theobromine, barsView, "")))
		}
		if len(rows.Rows) > 0 {
			p.More = append(p.More, bar("What of it is here", figure(len(rows.Rows))), rows, says(notYours))
		}
	})
}
