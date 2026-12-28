package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/measured"
)

// The views of Pod to bar.
const (
	stepView     = "step"
	machineView  = "machine"
	machinesView = "machines"
	heapView     = "heap"
	runsView     = "runs"
	dryersView   = "dryers"
	roastsView   = "roasts"
)

// runDial is the heap whose days are charted.
const runDial = "pod.run"

// firstRun is the heap that is shown at first.
const firstRun = "a-ps1d0d5"

// The groups of the steps and of the machines.
const (
	onTheFarm    = "On the farm"
	inTheFactory = "In the factory"
	cutOpen      = "Cut open, stage by stage"
)

// What stands on every page of measured fermenting, drying or roasting and of any measurement (FR-038, FR-063).
const (
	noSchedule = "No one schedule suits all cacao."
	notYours   = "The figures are of that study's samples, not of your own bar."
)

func (b *Book) podRack(r dials.Rack) {
	d := upTo(len(b.Sets.Runs) - 1)
	d.First = slices.IndexFunc(b.Sets.Runs, func(r measured.Run) bool { return r.ID == firstRun })
	r[runDial] = d
}

func (b *Book) pod(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.steps(), true
	case stepView:
		return b.thing(step, at.ID, b.all(step), nil)
	case machinesView:
		return b.machines(), true
	case machineView:
		return b.machine(at)
	case heapView:
		return b.heap(b.Sets.Runs[d.At(runDial)]), true
	case runsView:
		return b.runs(d), true
	case dryersView:
		return b.tabled("drying", at.From, way("Drying", Pod, stepView, "s-dry"))
	case roastsView:
		return b.tabled("roasting-programmes", at.From, way("Roasting", Pod, stepView, "s-roast"))
	}
	return leaves.Leaf{}, false
}

// inShort is what the cards of the steps with no photograph say of them.
var inShort = map[string]string{
	"s-grind": "The nib is ground until its fat melts and it runs.", "s-alkali": "An alkali makes cocoa darker and milder.", "s-mix": "Mass, butter, sugar and milk come together.",
	"s-refine": "The grains are ground finer than the tongue can feel.",
}

// steps is the page Pod to bar opens on: the farm, then the factory (FR-035).
func (b *Book) steps() leaves.Leaf {
	number := 0
	cards := func(group string) (out leaves.Grid) {
		out.Gap, out.Px, out.Low = 12, 38, 230
		for _, t := range b.Almanac.Group(step, group) {
			number++
			card := leaves.Card{Name: fmt.Sprintf("%d. %s", number, t.Name), Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(step + "/" + t.ID))}
			if !card.Picture.Has() {
				card.Says = []string{inShort[t.ID]}
			}
			out.Cards = append(out.Cards, card)
		}
		return out
	}
	farm, factory := cards(onTheFarm), cards(inTheFactory)
	head := func(name string, g leaves.Grid) leaves.Block { return bar(name, count(len(g.Cards), "steps")) }
	in := func(g leaves.Grid, across int) leaves.Grid {
		g.Across = across
		return g
	}
	return leaves.Leaf{
		Title: "Pod to bar", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 3, Blocks: []leaves.Block{head(onTheFarm, farm), in(farm, 1)}}, {Share: 10, Blocks: []leaves.Block{head(inTheFactory, factory), in(factory, 4)}}},
		Tall: []leaves.Block{head(onTheFarm, farm), in(farm, 3), head(inTheFactory, factory), in(factory, 3)},
		Foot: []leaves.Button{way("Machines and tools", Pod, machinesView, ""), way("Days in the heap", Pod, heapView, ""), way("Growing", Plant, partView, "growing")},
	}
}

// heap is the days of one heap of beans, its warmth over the acidity of the bean (FR-037).
func (b *Book) heap(run measured.Run) leaves.Leaf {
	last := run.Warmth[len(run.Warmth)-1].At
	warm := leaves.Draw{What: daily(run.Warmth, last, [2]float64{20, 55}, []float64{20, 30, 40, 50}, leaves.Round, leaves.Red, "Highest warmth of the day, °C"), Low: 330, Weight: 1}
	acid := leaves.Draw{What: daily(run.Acid, last, [2]float64{4, 7}, []float64{4, 5, 6, 7}, leaves.Square, leaves.Cyan, run.Of), Low: 330, Weight: 1}
	stored := count(int(run.Stored), "days")
	switch run.Stored {
	case 0:
		stored = notGiven
	case 1:
		stored = "1 day"
	}
	hottest := slices.MaxFunc(run.Warmth, func(a, z measured.Point) int { return int(a.Value*100) - int(z.Value*100) })
	name := leaves.Name{Name: "One heap, " + leaves.Num(run.Days) + " days", Under: run.Name}
	facts := leaves.Facts{Rows: [][2]string{{"Pods kept before opening", stored}, {"Pulp taken off first", run.Depulped}, {"In the heap", leaves.Num(run.Days) + " days"}, {"Thin line", "standard deviation"}}}
	words := flat([]leaves.Block{
		says(fmt.Sprintf("It was warmest on day %s, at %s °C. The bean grows more acid as acids move into it.", leaves.Num(hottest.At), hottest.Printed)), says("The dashed line only joins the points; nothing was measured between them."),
		says(notYours + " " + noSchedule),
	}, b.pages.See("See also", "step/s-ferment", "principle/heap", "page/aroma"))
	return leaves.Leaf{
		Title: "Days in the heap", Kind: compendium.Measured, Credit: b.paper(run.Study) + ", " + b.licence(run.Study) + ".", Middle: back(Pod),
		Wide: []leaves.Column{{Share: 1.7, Blocks: []leaves.Block{warm, acid}}, {Share: 1, Blocks: append([]leaves.Block{name, facts}, words...)}}, Tall: append([]leaves.Block{name, warm, acid, facts}, words...),
		Foot: []leaves.Button{way("All runs", Pod, runsView, ""), way("The study", Science, studyView, run.Study)},
	}
}

// daily is what was measured day by day, each point with how far its samples spread.
func daily(of []measured.Point, last float64, y [2]float64, ticks []float64, shape leaves.Shape, hue, name string) leaves.Drawing {
	const line, end, dot, px, aside, up = 5, 12, 14, 34, 22, 12
	var days []float64
	for d := range int(last) + 1 {
		days = append(days, float64(d))
	}
	return leaves.Charted(leaves.Axes{X: [2]float64{0, last}, Y: y, XTicks: days, YTicks: ticks, XName: "days", YName: name, Left: 90}, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		var at [][2]float64
		for _, p := range of {
			at = append(at, c.At(p.At, p.Value))
		}
		out = append(out, leaves.Poly{At: at, Edge: 4, Dash: [2]float64{14, 10}})
		for i, p := range of {
			top := at[i]
			if p.Spread > 0 {
				low := c.At(p.At, p.Value-p.Spread)
				top = c.At(p.At, p.Value+p.Spread)
				out = append(out, leaves.Line(low[0], low[1], top[0], top[1], line, ""), leaves.Line(low[0]-end, low[1], low[0]+end, low[1], line, ""), leaves.Line(top[0]-end, top[1], top[0]+end, top[1], line, ""))
			}
			out = append(out, leaves.Dot(at[i][0], at[i][1], shape, hue, dot)...)
			words := leaves.Text{Words: p.Printed, X: at[i][0] + aside, Y: top[1] - up, Px: px, Looks: leaves.Bold, Halo: true}
			if i == len(of)-1 {
				words.X, words.Anchor = at[i][0]-aside, leaves.End
			}
			out = append(out, words)
		}
		return out
	})
}

// runs is the heaps to choose from.
func (b *Book) runs(d leaves.Reckoner) leaves.Leaf {
	const all = 15
	rows := make([]leaves.Item, len(b.Sets.Runs))
	for i, r := range b.Sets.Runs {
		rows[i] = leaves.Item{Name: r.Name, Under: "pulp taken off first: " + r.Depulped, End: leaves.Num(r.Days) + " days", Act: leaves.To(leaves.At(Pod, heapView, ""), leaves.Preset{Dial: runDial, To: i})}
		if i == d.At(runDial) {
			rows[i].Name += " (showing)"
		}
	}
	return compendium.List{Title: "Fifteen heaps", Kind: compendium.Measured, Credit: b.paper("PMC11354155") + "; " + b.paper("PMC13565043") + ", CC BY 4.0.", Rows: rows, Wide: all, Tall: all, Middle: way("Days in the heap", Pod, heapView, "")}.Leaf(0)
}

// paper is a study by its first author and its year; licence is its terms.
func (b *Book) paper(id string) string {
	t := b.one(study, id)
	return factOf(t, "First author") + " and others, " + factOf(t, "Year")
}

func (b *Book) licence(id string) string { return factOf(b.one(study, id), "Licence") }

// table is figures of a study by their ID; nil for none.
func (b *Book) table(id string) *measured.Table {
	if i := slices.IndexFunc(b.Tables, func(t measured.Table) bool { return t.ID == id }); i >= 0 {
		return &b.Tables[i]
	}
	return nil
}

// tables are those of a study.
func (b *Book) tables(id string) (out []*measured.Table) {
	for i := range b.Tables {
		if b.Tables[i].Study == id {
			out = append(out, &b.Tables[i])
		}
	}
	return out
}

// How large the words of a table of a study are: those of one with much in a row are smaller.
const (
	tablePx      = 36
	tableLeastPx = 32
)

// columnShares is how wide each column of a table is against the others, by the longest it holds; also the size of its
// words.
func columnShares(t *measured.Table) (shares []float64, px int) {
	const longest, air, room = 30, 3, 80 // in letters; a cell longer than the longest takes two lines
	sum := 0
	for i, head := range t.Heads {
		most := 0
		for _, word := range strings.Fields(head) {
			most = max(most, utf8.RuneCountInString(word))
		}
		for _, r := range t.Rows {
			most = max(most, min(utf8.RuneCountInString(r[i]), longest))
		}
		sum += most + air
		shares = append(shares, float64(most+air))
	}
	if sum > room {
		return shares, tableLeastPx
	}
	return shares, tablePx
}

// scheduled are the tables of fermenting, drying and roasting, which no one schedule suits (FR-038).
var scheduled = []string{"drying", "roasting-programmes", "roasting-flavanols", "overfermented"}

// tabled is a table of a study as a page (FR-061 to FR-063).
func (b *Book) tabled(id string, from int, middle leaves.Button) (leaves.Leaf, bool) {
	const wide, tall = 11, 18
	t := b.table(id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	said := append(slices.Clone(t.Says), notYours)
	if slices.Contains(scheduled, id) {
		said = append(said, noSchedule)
	}
	shares, px := columnShares(t)
	each := leaves.Listing{Rows: len(t.Rows), Wide: wide, Tall: tall}
	if px < tablePx { // rows of two lines
		each.Wide, each.Tall = 8, 13
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(t.Rows), each, from)
		return []leaves.Block{leaves.Table{Heads: t.Heads, Rows: t.Rows[of.From:of.To], Shares: shares, Px: px, Low: 60, Most: 90}, leaves.Say{Words: said, Whole: true}}
	}
	out := leaves.Leaf{
		Title: t.Name, Kind: compendium.Measured, Credit: b.paper(t.Study) + ", " + b.licence(t.Study) + ".", Middle: middle, Listing: each,
		Wide: []leaves.Column{{Share: 1, Blocks: page(each.Wide)}}, Tall: page(each.Tall),
	}
	if middle.Act.Link != leaves.At(Science, studyView, t.Study) {
		out.Foot = append(out.Foot, way("The study", Science, studyView, t.Study))
	}
	if id == "roasting-programmes" {
		out.Foot = append(out.Foot, way("What roasting leaves", Science, tableView, "roasting-flavanols"))
	}
	return out, true
}

// toolShots are how many tools with a photograph the page of the machines shows.
const toolShots = 9

// machines is the machines that are cut open beside the tools.
func (b *Book) machines() leaves.Leaf {
	rows := func(of []*almanac.Thing) leaves.Items {
		out := leaves.Items{Low: 70, Most: 110}
		for _, t := range of {
			row := leaves.Item{Name: t.Name, Act: b.pages.Act(told.Ref(machine + "/" + t.ID))}
			if m := mechanism(t.ID); m != nil {
				row.End = count(len(m.Stages), "stages")
			}
			out.Rows = append(out.Rows, row)
		}
		return out
	}
	open := b.Almanac.Group(machine, cutOpen)
	others := b.Almanac.Of(machine).Where(func(t *almanac.Thing) bool { return t.Group != cutOpen })
	tools := []leaves.Block{bar("Tools", figure(len(b.all(tool)))), leaves.Grid{Across: 3, Px: 36, Low: 260, Cards: b.pages.Cards(tool, b.all(tool), toolShots)}}
	left := []leaves.Block{bar(cutOpen, figure(len(open))), rows(open), bar("Other machines", figure(len(others))), rows(others)}
	across := rows(open)
	across.Across = 2
	more := rows(others)
	more.Across = 2
	return leaves.Leaf{
		Title: "Machines and tools", Kind: compendium.Sourced, Credit: "Machines: drawn for InkCacao, from old books and patents. " + eachOwn, Middle: back(Pod),
		Wide: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1.5, Blocks: tools}}, Tall: flat([]leaves.Block{left[0], across, left[2], more}, tools),
		Foot: []leaves.Button{way("All the tools", Workshop, toolsView, ""), way("Patents", History, compendium.PatentsView, "")},
	}
}
