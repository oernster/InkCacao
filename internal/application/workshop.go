package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/measured"
)

// The views of Workshop.
const (
	toolView       = "tool"
	toolsView      = "tools"
	techniqueView  = "technique"
	techniquesView = "techniques"
	faultView      = "fault"
	faultsView     = "faults"
	recipeView     = "recipe"
	recipesView    = "recipes"
	groupedView    = "recipes-of" // the recipes of a group, by its place in recipeGroups
	ofView         = "of"         // the recipes of one thing
)

const workshopCredit = "Words: " + wiki + ". Recipes: Wikibooks and old books. " + eachOwn

// door is one of the four that Workshop opens on, with a thing whose photograph stands for it.
type door struct {
	sort, name, view, button string
	face                     [2]string
	some                     []string
}

var fourDoors = []door{
	{technique, "Techniques", techniquesView, "Techniques", [2]string{kind, "couverture"}, []string{"t-seed", "t-table", "t-sousvide", "t-enrobe", "t-emulsion"}},
	{tool, "Tools", toolsView, "Tools", [2]string{tool, "molinillo"}, []string{"metate", "molinillo", "pot", "trembleuse", "mould"}},
	{almanac.RecipeSort, "Recipes", recipesView, "Recipes", [2]string{sweet, "truffle"}, []string{"truffles", "hotchocolate", "mousse", "farmer-caramels", "rockyroad1"}},
	{fault, "When it goes wrong", faultsView, "Faults", [2]string{fault, "f-fatbloom"}, []string{"f-fatbloom", "f-sugarbloom", "f-seizing", "f-untempered", "f-overtempered"}},
}

func (b *Book) workshop(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.doors(), true
	case toolsView:
		return b.list("Tools", tool, b.all(tool), at.From, back(Workshop)), true
	case toolView:
		return b.thing(tool, at.ID, b.all(tool), nil)
	case techniquesView:
		return b.list("Techniques", technique, b.all(technique), at.From, back(Workshop)), true
	case techniqueView:
		return b.technique(at.ID)
	case faultsView:
		return b.list("When it goes wrong", fault, b.all(fault), at.From, back(Workshop)), true
	case faultView:
		return b.fault(at.ID)
	case recipesView:
		return b.recipes(), true
	case groupedView:
		return b.grouped(at.ID, at.From)
	case ofView:
		return b.recipesOf(told.Ref(at.ID), at.From)
	case recipeView:
		return b.recipe(at.ID, at.From)
	}
	return leaves.Leaf{}, false
}

// doors is the page Workshop opens on, with how many stand behind each (FR-065).
func (b *Book) doors() leaves.Leaf {
	out := leaves.Leaf{Title: "Workshop", Kind: compendium.Sourced, Credit: workshopCredit}
	for _, d := range fourDoors {
		many, rows := len(b.all(d.sort)), leaves.Items{Low: 62, Most: 90}
		if d.sort == almanac.RecipeSort {
			many = len(b.Almanac.Recipes.All())
		}
		for _, id := range d.some {
			ref := told.Ref(d.sort + "/" + id)
			room, _ := b.pages.Link(ref)
			rows.Rows = append(rows.Rows, leaves.Item{Name: room.Name, Act: b.pages.Act(ref)})
		}
		shot := b.pages.Shot(b.one(d.face[0], d.face[1]).Photographs[0], 210, 0, 1)
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: flat([]leaves.Block{bar(d.name, figure(many))}, shot, []leaves.Block{rows})})
		out.Foot = append(out.Foot, way(d.button, Workshop, d.view, ""))
	}
	out.Tall = []leaves.Block{leaves.Split{Weight: 1, Parts: out.Wide[:2]}, leaves.Split{Weight: 1, Parts: out.Wide[2:]}}
	return out
}

// seeding is how chocolate is tempered with seeds, in the app's own words after its sources.
var seeding = []string{
	"Melt most of the chocolate, past the point where every crystal is gone.", "Stir in pieces of tempered chocolate: they are the seeds.", "Keep stirring while it cools.",
	"Warm it a little to its working temperature.", "Try it: a thin smear should set firm and glossy.",
}

// technique is the page of one; that of the seeds has its steps and how warm a source has it.
func (b *Book) technique(id string) (leaves.Leaf, bool) {
	const seeds = "t-seed"
	if id != seeds {
		return b.thing(technique, id, b.all(technique), nil)
	}
	t, face := b.one(technique, id), b.one(kind, "couverture").Photographs[0]
	var of []measured.Temper
	for _, c := range b.Sets.Of(tempered) {
		if c.Name == dark55 || c.Name == milk36 || c.Name == "White, 28%" {
			of = append(of, c)
		}
	}
	warm := []leaves.Block{bar("How warm? One source, °C", ""), b.temperTable(of, "", named)}
	how := []leaves.Block{leaves.Name{Name: t.Name, Under: "a technique for small amounts"}, leaves.Steps{Steps: seeding, First: 1}}
	see := b.pages.See("See also", t.See...)
	return b.own(technique, t, b.all(technique), leaves.Leaf{
		Title: t.Name, Kind: compendium.Sourced, Credit: "Temperatures: " + b.paper(tempered) + ", " + b.licence(tempered) + ". Steps in the app's own words. " + b.pages.Credit(nil, face),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(b.pages.Shot(face, 300, 0, 1), warm)}, {Share: 1.1, Blocks: flat(how, see)}}, Tall: flat(b.pages.Shot(face, 300, 0, 1), how, warm, see),
		Foot: []leaves.Button{way("Tempering, step by step", Crystals, temperingView, "")},
	}), true
}

// mayBe is what every fault's page says of its causes (FR-069).
const mayBe = "What may be the cause, as the sources tell it. None is certain: a batch may go wrong in more ways than one."

// fault is what may have gone wrong; seizing is drawn, for no free photograph of it was found.
func (b *Book) fault(id string) (leaves.Leaf, bool) {
	const seizing = "f-seizing"
	if id != seizing {
		return b.thing(fault, id, b.all(fault), func(_ *almanac.Thing, p *compendium.Page) { p.First = append(p.First, says(mayBe)) })
	}
	t := b.one(fault, id)
	drawing := []leaves.Block{bar("Why it goes stiff", ""), leaves.Draw{What: seized, Low: 420, Weight: 1}, leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: butterFill, Words: "cocoa butter"}, {Fill: white, Words: "sugar"}, {Fill: milkFill, Words: "water"}}}}
	words := flat([]leaves.Block{
		leaves.Name{Name: t.Name, Under: t.Under},
		leaves.Told{Parts: [][2]string{{"What you see", "Melted chocolate goes stiff and grainy all at once."}, {"What may be the cause", t.Says()[0]}, {"What can be done", "It can still go into a ganache: enough hot liquid coats every grain again and it flows."}}}, says(mayBe),
	}, b.pages.See("See also", t.See...))
	return b.own(fault, t, b.all(fault), beside(leaves.Leaf{Title: t.Name, Kind: compendium.Schematic, Credit: drawn + " Not to scale. Words: " + compendium.Tellers(t.Words) + "."}, 1.15, drawing, words)), true
}

// seized are grains of sugar in fat, dry and with one drop of water that they gather in.
func seized(r leaves.Room) (out []leaves.Mark) {
	const gap, foot, px = 40, 56, 34
	apart := [][2]float64{{.18, .25}, {.45, .2}, {.74, .3}, {.3, .55}, {.6, .55}, {.84, .62}, {.2, .82}, {.48, .84}, {.76, .86}}
	gathered := [][2]float64{{-2, -1.7}, {0, -2.6}, {2, -1.7}, {-2.8, 0}, {0, -.4}, {2.8, 0}, {-1.6, 1.8}, {1.2, 1.9}, {0, 3.6}}
	half, high := (r.W-gap)/2, r.H-foot
	size := min(half, high) / 14
	for k, words := range []string{"melted, dry", "one drop of water"} {
		left := float64(k) * (half + gap)
		out = append(out, leaves.Box(left, 0, half, high, butterFill, 5))
		if k > 0 {
			out = append(out, leaves.Disc{X: left + half/2, Y: high / 2, R: size * 5.2, Fill: milkFill, Edge: 5})
		}
		for i := range apart {
			x, y := left+half*apart[i][0], high*apart[i][1]
			if k > 0 {
				x, y = left+half/2+gathered[i][0]*size, high/2+gathered[i][1]*size
			}
			out = append(out, leaves.Box(x-size*.8, y-size*.8, size*1.6, size*1.6, white, 4))
		}
		out = append(out, leaves.Text{Words: words, X: left + half/2, Y: r.H - 12, Px: px, Anchor: leaves.Middle})
	}
	return out
}
