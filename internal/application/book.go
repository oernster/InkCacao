// Package application is what InkCacao tells: a book of eleven subjects over what is built in, each subject in
// files of its own.
package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/lands"
	"inkcacao/internal/domain/measured"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "InkCacao"
	Motto = "From the cacao tree to the chocolate bar"
)

// The subjects, in the order of the front page (FR-001).
const (
	World leaves.Subject = iota + 1
	Plant
	Pod
	Chocolate
	Drinks
	Crystals
	Science
	Theobromine
	Workshop
	History
	Laboratory
)

// The sorts of the things.
const (
	country   = "country"
	place     = "place"
	protected = "protected"
	part      = "part"
	cluster   = "cluster"
	oldname   = "oldname"
	variety   = "variety"
	species   = "species"
	genus     = "genus"
	pest      = "pest"
	step      = "step"
	machine   = "machine"
	kind      = "kind"
	product   = "product"
	sweet     = "sweet"
	law       = "law"
	drink     = "drink"
	form      = "form"
	principle = "principle"
	molecule  = "molecule"
	study     = "study"
	tool      = "tool"
	technique = "technique"
	fault     = "fault"
	custom    = "custom"
)

// Whose the words, the outlines and the harvests are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	outlines = "Outlines: Natural Earth, public domain."
	eachOwn  = "Each photograph is credited on its own page."
	drawn    = "Drawn for InkCacao."
	kew      = "Kew, World Checklist of Vascular Plants, CC BY"
	pubchem  = "PubChem, public domain"
	fao      = "FAO, FAOSTAT, CC BY 4.0"
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Held is what is built in.
type Held struct {
	Almanac   *almanac.Almanac
	Outlines  *countries.Outlines
	Lands     *lands.List
	Dots      []lands.Dot
	Ranges    []lands.Range
	Sets      *measured.Sets
	Laws      []measured.Law
	Figures   []measured.Food
	Tables    []measured.Table
	Molecules []*molecules.Molecule
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	lab     *compendium.Laboratory
	today   func() dates.Date
}

// New is the app over what is built in; today is the tablet's clock.
func New(held Held, today func() dates.Date) *Book {
	b := &Book{Held: held, today: today}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	b.lab = b.laboratory()
	return b
}

// home is where the pages of a sort are and what one of them is called, with the way back to the page that lists them.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: subjects[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

// theList is the way back where the name of the list has no room at the foot of the portrait layout.
const theList = "The list"

var homes = map[string]compendium.Home{
	country:            home("the country", World, countryView, subjects[World-1], opened(World)),
	place:              home("the place", World, placeView, "Places", leaves.At(World, placesView, "")),
	protected:          home("the protected name", World, protectedView, theList, leaves.At(World, protectedsView, "")),
	part:               home("the part", Plant, partView, "Parts", leaves.At(Plant, partsView, "")),
	cluster:            home("the cluster", Plant, clusterView, "Clusters", leaves.At(Plant, namesView, "")),
	oldname:            home("the old name", Plant, oldnameView, "Names", leaves.At(Plant, namesView, "")),
	variety:            home("the variety", Plant, varietyView, "Varieties", leaves.At(Plant, varietiesView, "")),
	species:            home("the species", Plant, speciesView, "Relatives", leaves.At(Plant, relativesView, "")),
	genus:              home("the genus", Plant, genusView, "Relatives", leaves.At(Plant, relativesView, "")),
	pest:               home("the pest", Plant, pestView, "Pests", leaves.At(Plant, pestsView, "")),
	step:               home("the step", Pod, stepView, "Steps", opened(Pod)),
	machine:            home("the machine", Pod, machineView, "Machines", leaves.At(Pod, machinesView, "")),
	kind:               home("the kind", Chocolate, kindView, "Kinds", opened(Chocolate)),
	product:            home("the product", Chocolate, productView, theList, leaves.At(Chocolate, productsView, "")),
	sweet:              home("the sweet", Chocolate, sweetView, "Sweets", leaves.At(Chocolate, sweetsView, "")),
	law:                home("the law", Chocolate, lawView, "The law", leaves.At(Chocolate, lawsView, "")),
	drink:              home("the drink", Drinks, drinkView, subjects[Drinks-1], opened(Drinks)),
	form:               home("the form", Crystals, formView, subjects[Crystals-1], opened(Crystals)),
	principle:          home("the principle", Science, principleView, subjects[Science-1], opened(Science)),
	molecule:           home("the molecule", Science, moleculeView, theList, leaves.At(Science, moleculesView, "")),
	study:              home("the study", Science, studyView, "Studies", leaves.At(Science, studiesView, "")),
	tool:               home("the tool", Workshop, toolView, "Tools", leaves.At(Workshop, toolsView, "")),
	technique:          home("the technique", Workshop, techniqueView, theList, leaves.At(Workshop, techniquesView, "")),
	fault:              home("the fault", Workshop, faultView, "Faults", leaves.At(Workshop, faultsView, "")),
	almanac.RecipeSort: home("the recipe", Workshop, recipeView, "Recipes", leaves.At(Workshop, recipesView, "")),
	custom:             home("the custom", History, customView, "Customs", leaves.At(History, customsView, "")),
}

var subjects = []string{"World", "Plant", "Pod to bar", "Chocolate", "Drinks", "Crystals", "Science", "Theobromine", "Workshop", "History", "Laboratory"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// NotFor is why there is nothing to write on a page (FR-016).
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.worldRack(r)
	b.podRack(r)
	b.insideRack(r)
	b.scienceRack(r)
	b.crystalsRack(r)
	b.lab.Rack(r)
	b.ownRack(r)
	return r
}

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, turned string) dials.Set {
	r := b.Rack()
	return b.lab.Settled(r, ownSettled(r, set, turned), turned)
}

// Leaf is a page, whose ways on can be told apart (FR-001 to FR-088).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	if !has {
		return leaves.Leaf{}, false
	}
	return b.pages.Apart(at, of), true
}

func (b *Book) leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.Subject {
	case World:
		return b.world(at, d)
	case Plant:
		return b.plant(at, d)
	case Pod:
		return b.pod(at, d)
	case Chocolate:
		return b.chocolate(at, d)
	case Drinks:
		return b.drinks(at)
	case Crystals:
		return b.crystals(at, d)
	case Science:
		return b.science(at, d)
	case Theobromine:
		return b.theobromine(at, d)
	case Workshop:
		return b.workshop(at)
	case History:
		return b.past(at)
	case Laboratory:
		return b.experiments(at, d)
	}
	return leaves.Leaf{}, false
}

// Behind are the subjects' sources that About these figures names besides those on their pages (FR-004).
func (b *Book) Behind(of leaves.Subject) []string { return behind[of-1] }

// finds are the sorts that Find finds under each subject.
var finds = map[leaves.Subject][]string{
	World: {country, place, protected}, Plant: {part, cluster, oldname, variety, species, genus, pest}, Pod: {step, machine}, Chocolate: {kind, product, sweet, law}, Drinks: {drink}, Crystals: {form},
	Science: {principle, molecule, study}, Workshop: {tool, technique, fault, almanac.RecipeSort}, History: {almanac.MomentSort, almanac.PersonSort, custom},
}

// alone are the pages under each subject that are of no one thing, which Find finds by their titles.
var alone = map[leaves.Subject][]string{
	World: {harvestsView}, Plant: {flowerView, podView, namesView, originView}, Pod: {heapView, dryersView, roastsView}, Chocolate: {insideView}, Crystals: {temperingView, workingView, bloomView, microscopeView, fatView},
	Science: {flowView, aromaView}, Theobromine: {differView, barsView}, History: {firstView, labourView}, Laboratory: {compendium.ScalerView, compendium.MixView, percentView, ganacheView, amountView, compendium.WarmthView},
}

// Entries are what Find finds under a subject (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	out := leaves.PagesOf(b, of, alone[of]...)
	if of == Theobromine {
		return append(out, b.foodEntries()...)
	}
	return append(out, b.pages.Entries(finds[of]...)...)
}

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

// some are the things of a sort by their IDs.
func (b *Book) some(sort string, ids ...string) (out []*almanac.Thing) {
	for _, id := range ids {
		out = append(out, b.one(sort, id))
	}
	return out
}

func (b *Book) many(sort, what string) string { return count(len(b.all(sort)), what) }

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *compendium.Page)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := compendium.Page{Ref: told.Ref(sort + "/" + id), Thing: t, Beside: compendium.Refs(sort, beside)}
	if more != nil {
		more(t, &p)
	}
	return b.pages.Leaf(p), true
}

// own makes a page that of a thing: its arrows, its article, its notes and its way back.
func (b *Book) own(sort string, of *almanac.Thing, beside []*almanac.Thing, out leaves.Leaf) leaves.Leaf {
	like := b.pages.Leaf(compendium.Page{Ref: told.Ref(sort + "/" + of.ID), Thing: of, Beside: compendium.Refs(sort, beside)})
	out.Matter, out.Article, out.Arrows, out.Before, out.After = like.Matter, like.Article, like.Arrows, like.Before, like.After
	if !out.Middle.Act.Does() {
		out.Middle = like.Middle
	}
	if of.Article() != "" {
		out.Foot = append(out.Foot, leaves.Button{Label: compendium.ReadAbout, Act: leaves.Read()})
	}
	return out
}

// list is a page of things as rows.
func (b *Book) list(title, sort string, of []*almanac.Thing, from int, middle leaves.Button, over ...leaves.Block) leaves.Leaf {
	return compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(sort, of), Wide: 14, Tall: 14, Over: over, Middle: middle}.Leaf(from)
}

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// pair is two columns within a page.
func pair(share float64, left, right []leaves.Block) leaves.Split {
	return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}}
}

// says is some words of the app's own, whole.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

// aside is a remark of the app's own.
func aside(words string) leaves.Say {
	return leaves.Say{Words: []string{words}, Whole: true, Looks: leaves.Slanted}
}

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

func count(n int, what string) string { return figure(n) + " " + what }

func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// factOf is a fact of a thing by its name; empty where it has none.
func factOf(t *almanac.Thing, name string) string {
	i := slices.IndexFunc(t.Facts, func(f told.Fact) bool { return f.Name == name })
	if i < 0 {
		return ""
	}
	return t.Facts[i].Value
}

// notKnown stands for whatever no source gives (FR-005).
const notKnown = "not known"

// chosen is a button that puts a dial.
func chosen(label, dial string, to int) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

// upTo is a dial from 0 to a last one, by steps of one.
func upTo(last int) dials.Dial {
	return dials.Dial{Most: last, Per: 1, Taps: [][2]int{{max(last, 1), 1}}}
}
