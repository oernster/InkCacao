package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Plant.
const (
	partView      = "part"
	partsView     = "parts"
	clusterView   = "cluster"
	oldnameView   = "oldname"
	varietyView   = "variety"
	varietiesView = "varieties"
	speciesView   = "species"
	genusView     = "genus"
	pestView      = "pest"
	podView       = "pod"
	flowerView    = "flower"
	namesView     = "names"
	originView    = "origin"
	relativesView = "relatives"
	everyView     = "every"
	wildView      = "wild"
	pestsView     = "pests"
	byKindView    = "by-kind"
	attackedView  = "attacked"
)

// The photographs of the pages that are of more than one thing.
const (
	treeShot    = "a-cacao-tree-in-ghana"
	cutPodShot  = "cocoa-beans-in-cocoa-pod-at-el-trapiche-costa-rica"
	flowerShot  = "theobroma-cacao-flower-macro"
	midgeShot   = "forcipomyia-p1560805a"
	threeShot   = "tres-variedades-de-cacao"
	plateShot   = "cacau-boom-maria-sibylla-merian-1705-plate-xxvi"
	partsShot   = "kohler-s-medizinal-pflanzen-in-naturgetreuen-abbildungen-mit"
	genesShot   = "karyotype-of-cacao"
	kinShot     = "theobroma-fruits"
	pestsShot   = "cacao-black-pod-rot-38577373995"
	branchShot  = "branche-de-cacaoyer"
	motamayor   = "Clusters: Motamayor and others, 2008, public domain by its own declaration."
	allTogether = "all"
)

func (b *Book) plant(at leaves.Link, _ leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.fiveGroups(), true
	case partView:
		return b.thing(part, at.ID, b.all(part), nil)
	case partsView:
		return b.list("Parts of the plant", part, b.all(part), at.From, back(Plant)), true
	case clusterView:
		return b.thing(cluster, at.ID, b.all(cluster), func(_ *almanac.Thing, p *compendium.Page) {
			p.Foot = []leaves.Button{way("The study", Science, studyView, "clusters")}
		})
	case oldnameView:
		return b.thing(oldname, at.ID, b.all(oldname), nil)
	case varietyView:
		return b.thing(variety, at.ID, b.all(variety), nil)
	case varietiesView:
		return b.list("Varieties", variety, b.all(variety), at.From, back(Plant)), true
	case podView:
		return b.cutPod(), true
	case flowerView:
		return b.flower(), true
	case namesView:
		return b.names(), true
	case originView:
		return b.origin(), true
	case genusView:
		return b.thing(genus, at.ID, b.all(genus), nil)
	case relativesView:
		return b.relatives(), true
	case everyView:
		return b.everySpecies(at.From), true
	case wildView:
		return b.wild(), true
	case speciesView:
		return b.speciesPage(at.ID)
	case pestsView:
		return b.pests(), true
	case byKindView:
		return b.pestsBy("Pests by kind", func(t *almanac.Thing) []string { return []string{t.Group} }), true
	case attackedView:
		return b.pestsBy("What they attack", func(t *almanac.Thing) []string { return strings.Split(factOf(t, "What it attacks"), ", ") }), true
	case pestView:
		return b.thing(pest, at.ID, b.all(pest), nil)
	}
	return leaves.Leaf{}, false
}

// told are the words of a thing, the first so many of them; 0 for all.
func (b *Book) words(sort, id string, most int) []string {
	of := b.one(sort, id).Says()
	if most > 0 {
		of = of[:min(most, len(of))]
	}
	return of
}

// fiveGroups is the page Plant opens on (FR-030).
func (b *Book) fiveGroups() leaves.Leaf {
	card := func(name, under, shot, view string) leaves.Card {
		return leaves.Card{Name: name, Under: []string{under}, Picture: b.pages.Picture(shot), Act: leaves.To(leaves.At(Plant, view, ""))}
	}
	cards := leaves.Grid{Across: 2, Low: 270, Cards: []leaves.Card{
		card("Ten clusters", "told apart by their genes", genesShot, namesView), card("Old names and varieties", fmt.Sprintf("%d names, %d varieties", len(b.all(oldname))-1, len(b.all(variety))), threeShot, varietiesView),
		card("The relatives", b.many(species, "accepted species"), kinShot, relativesView), card("Pests and diseases", b.many(pest, "of them"), pestsShot, pestsView),
	}}
	words := []leaves.Block{leaves.Name{Name: "Theobroma cacao", Under: "the cacao tree"}, leaves.Say{Words: append(b.words(part, "tree", 0), b.words(part, "cauliflory", 2)...)}}
	parts := leaves.See{Ways: []leaves.Button{way(fmt.Sprintf("Parts of the plant, %d", len(b.all(part))), Plant, partsView, "")}}
	shot := b.pages.Shot(treeShot, 560, 0, 1)
	return leaves.Leaf{
		Title: "Plant", Kind: compendium.Sourced, Credit: "Words: " + wiki + "; " + kew + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: append(shot, parts)}, {Share: 1.9, Blocks: append(words[:2:2], cards)}},
		Tall: []leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: shot}, {Share: 1.1, Blocks: append(words[:2:2], parts)}}}, cards},
		Foot: []leaves.Button{way("Flower and midge", Plant, flowerView, ""), way("A pod cut through", Plant, podView, ""), way("Where it comes from", Plant, originView, "")},
	}
}

// parted are the five parts that the drawing of a pod names, with where each leads (FR-031).
var parted = []struct {
	name string
	ref  told.Ref
	from told.Ref
}{
	{"Husk", "part/pod", "part/pod"}, {"Pulp", "part/pulp", "part/pulp"}, {"Bean", "part/seeds", "part/seeds"}, {"Shell", "step/s-winnow", ""}, {"Nib", "product/nibs", "product/nibs"},
}

func (b *Book) cutPod() leaves.Leaf {
	var rows [][2]string
	for _, p := range parted {
		if of := b.Almanac.One(p.from); of != nil {
			rows = append(rows, [2]string{p.name, of.Says()[0]})
		}
	}
	told := leaves.Told{Parts: rows}
	see := b.pages.See("See also", "step/s-ferment", "step/s-winnow", "product/butter")
	drawing := leaves.Draw{What: leaves.Boxed(b.podDrawn), Low: 560, Most: 1000, Weight: 2}
	aside := aside("A tap on a name opens it.")
	return leaves.Leaf{
		Title: "A pod cut through", Kind: compendium.Schematic, Credit: drawn + " Not to scale. " + b.pages.Credit(b.one(part, "pod").Words, cutPodShot), Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1.5, Blocks: append([]leaves.Block{drawing, aside}, see...)}, {Share: 1, Blocks: append(b.pages.Shot(cutPodShot, 290, 0, 1), told)}},
		Tall: append([]leaves.Block{drawing, aside, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: b.pages.Shot(cutPodShot, 360, 0, 1)}, {Share: 1.2, Blocks: []leaves.Block{told}}}}}, see...),
	}
}

func (b *Book) flower() leaves.Leaf {
	words := flat([]leaves.Block{leaves.Name{Name: "A flower that needs a midge"}, leaves.Say{Words: b.words(part, "flowers", 0)}, bar("Pollination", ""), leaves.Say{Words: b.words(part, "pollination", 0)}},
		b.pages.See("See also", "part/flowers", "part/pollination", "part/cauliflory", "part/pod", "part/shade"))
	one, other := b.pages.Shot(flowerShot, 330, 0, 1), b.pages.Shot(midgeShot, 330, 0, 1)
	return leaves.Leaf{
		Title: "Flower and midge", Kind: compendium.Sourced, Credit: b.pages.Credit(append(slices.Clone(b.one(part, "flowers").Words), b.one(part, "pollination").Words...), flowerShot, midgeShot), Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(one, other)}, {Share: 1.1, Blocks: words}},
		Tall: append([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1.16, Blocks: one}, {Share: 1, Blocks: other}}}}, words...),
	}
}

// names is the ten clusters by the genes and the three old names of the trade, kept apart (FR-032).
func (b *Book) names() leaves.Leaf {
	clusters := leaves.Grid{Low: 72, Most: 96, Px: 38}
	for _, c := range b.all(cluster) {
		clusters.Cards = append(clusters.Cards, leaves.Card{Name: c.Name, Act: b.pages.Act(told.Ref(cluster + "/" + c.ID))})
	}
	wide, tall := clusters, clusters
	wide.Across, tall.Across = 2, 5
	found := says("A study of 2008 sorted cacao trees by their genes and found these ten groups. It named each after a place or an old name.")
	table := leaves.Table{Heads: []string{"An old name of the trade", "Is it one of the ten?"}, Shares: []float64{1, 1.3}, Low: 60, Most: 76}
	var words []string
	for _, t := range b.all(oldname) {
		if t.ID != allTogether {
			table.Rows = append(table.Rows, []string{t.Name, factOf(t, "One of the ten clusters")})
			table.Acts = append(table.Acts, b.pages.Act(told.Ref(oldname+"/"+t.ID)))
			words = append(words, t.Says()[0])
		}
	}
	first := bar("Ten clusters, by their genes", figure(len(b.all(cluster))))
	old := flat([]leaves.Block{bar("Three old names, kept as history", ""), table, leaves.Say{Words: words}}, b.pages.Shot(threeShot, 260, 400, 1))
	return leaves.Leaf{
		Title: "Ten clusters, three old names", Kind: compendium.Sourced, Credit: motamayor + " " + b.pages.Credit(b.one(oldname, allTogether).Words, threeShot), Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{first, wide, found}}, {Share: 1.35, Blocks: old}}, Tall: append([]leaves.Block{first, tall, found}, old...),
		Foot: []leaves.Button{way("Varieties", Plant, varietiesView, ""), way("The study", Science, studyView, "clusters"), way("The names together", Plant, oldnameView, allTogether), way("Where it comes from", Plant, originView, "")},
	}
}

// When cacao was tamed, in years before today, as its paper gives it, as it is often given and as residues tell.
const (
	latest, earliest, often = 2481, 13806, 3600
	oldest                  = 14000
)

// origin is where cacao comes from and the two ages that are given for its taming (FR-033).
func (b *Book) origin() leaves.Leaf {
	range_ := fmt.Sprintf("%s to %s years ago", leaves.Exact(latest), leaves.Exact(earliest))
	facts := leaves.Facts{Rows: [][2]string{{"The number usually given", "about " + leaves.Exact(often) + " years ago"}, {"What its paper gives", range_}, {"Residues at Santa Ana, Ecuador", b.Almanac.Moments.One("cacao-at-santa-ana-in-ecuador").Date}}}
	left := []leaves.Block{bar("How long ago was cacao tamed? Years before today", ""), leaves.Draw{What: ages, Low: 300, Most: 420}, facts, says("The two sources do not agree. Both are shown; neither is rounded to fit the other.")}
	home, see := leaves.Say{Words: b.words(part, "home", 0)}, b.pages.See("See also", "moment/cacao-at-santa-ana-in-ecuador", "part/genome", "part/genebanks", "part/home")
	return leaves.Leaf{
		Title: "Where it comes from", Kind: compendium.Sourced, Credit: "Interval: Cornejo and others, 2018, CC BY 4.0. " + b.pages.Credit(b.one(part, "home").Words, plateShot), Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1.25, Blocks: left}, {Share: 1, Blocks: flat(b.pages.Shot(plateShot, 420, 0, 1), []leaves.Block{home}, see)}},
		Tall: flat(left, []leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: b.pages.Shot(plateShot, 500, 0, 1)}, {Share: 1.3, Blocks: []leaves.Block{home}}}}}, see),
		Foot: []leaves.Button{way("Names and clusters", Plant, namesView, ""), way("The relatives", Plant, relativesView, "")},
	}
}

func ages(r leaves.Room) []leaves.Mark {
	const side, foot, each, tick, px, bold, top, deep = 30, 66, 2000, 12, 32, 34, 60, 62
	at := func(v float64) float64 { return r.W - side - v/oldest*(r.W-2*side) }
	base := r.H - foot
	out := []leaves.Mark{leaves.Line(at(oldest), base, at(0), base, 5, "")}
	for v := 0; v <= oldest; v += each {
		x := at(float64(v))
		out = append(out, leaves.Line(x, base, x, base+tick, 4, ""), leaves.Text{Words: leaves.Exact(float64(v)), X: x, Y: base + 48, Px: px, Anchor: leaves.Middle})
	}
	a, z := at(earliest), at(latest)
	out = append(out, leaves.Box(a, top, z-a, deep, leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}, 4),
		leaves.Text{Words: leaves.Exact(latest) + " to " + leaves.Exact(earliest) + " years: what the paper gives", X: (a + z) / 2, Y: top - 16, Px: bold, Looks: leaves.Bold, Anchor: leaves.Middle, Room: r.W, Least: 30},
		leaves.Line(at(often), top, at(often), base, 6, ""))
	return append(append(out, leaves.Dot(at(often), top+deep/2, leaves.Round, leaves.Red, 17)...), leaves.Text{Words: leaves.Exact(often) + ": the number often given", X: at(often) - 26, Y: base - 24, Px: bold, Looks: leaves.Bold, Anchor: leaves.End, Halo: true})
}

// pests are the diseases and the animals that harm the tree.
func (b *Book) pests() leaves.Leaf {
	all := b.all(pest)
	cards := leaves.Grid{Cards: b.pages.Cards(pest, all, 0), Low: 330, Px: 38, Gap: 14}
	rows := leaves.Items{Low: 80, Most: 130}
	for i, t := range all {
		if len(t.Photographs) == 0 {
			row := b.pages.Rows(pest, all[i:i+1])[0]
			rows.Rows = append(rows.Rows, row)
		}
	}
	wide, tall := cards, cards
	wide.Across, tall.Across = 3, 3
	return leaves.Leaf{
		Title: "Pests and diseases", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Plant),
		Wide: []leaves.Column{{Share: 1.7, Blocks: []leaves.Block{wide}}, {Share: 1, Blocks: []leaves.Block{rows}}}, Tall: []leaves.Block{tall, rows},
		Foot: []leaves.Button{way("By kind", Plant, byKindView, ""), way("By what it attacks", Plant, attackedView, "")},
	}
}

// pestsBy is the pests in groups by something told of them; one may stand in more than one.
func (b *Book) pestsBy(title string, by func(*almanac.Thing) []string) leaves.Leaf {
	var names []string
	groups := map[string][]leaves.Item{}
	for _, t := range b.all(pest) {
		for _, name := range by(t) {
			if groups[name] == nil {
				names = append(names, name)
			}
			groups[name] = append(groups[name], leaves.Item{Name: t.Name, Act: b.pages.Act(told.Ref(pest + "/" + t.ID))})
		}
	}
	const low, most = 58, 84
	var one, other []leaves.Block
	rows := 0
	for _, name := range names {
		blocks := []leaves.Block{bar(capital(name), figure(len(groups[name]))), leaves.Items{Rows: groups[name], Low: low, Most: most}}
		if rows*2 < len(b.all(pest))+len(names) {
			one = append(one, blocks...)
		} else {
			other = append(other, blocks...)
		}
		rows += len(groups[name]) + 1
	}
	out := beside(leaves.Leaf{Title: title, Kind: compendium.Sourced, Credit: "Words: " + wiki + ".", Middle: way("Pests", Plant, pestsView, "")}, 1, one, other)
	out.Tall = []leaves.Block{pair(1, one, other)}
	return out
}
