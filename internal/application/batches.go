package application

import (
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// measuredOf are the fields of a batch that are measured or chosen, as its page has them.
var measuredOf = []string{on, "melted", "cooled", "worked", diary.Pieces, "weighed", shine, snap}

// yields are recipes or batches as rows, each with how much it makes at its end.
func (b *Book) yields(all []record.Entry) []leaves.Kept {
	rows := b.mine.Kept(all, "", b.mine.Opens)
	for i, e := range all {
		rows[i].Most = 0
		if e.Sort == MyBatch {
			rows[i].End = e.Facts[diary.Pieces]
			continue
		}
		rows[i].Under = "your own from the start"
		if of := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); of != nil {
			rows[i].Under = "begun from " + of.Name
		}
		if w := e.Weight(); w.Sum > 0 {
			rows[i].End = diary.Grams(w.Sum)
		}
	}
	return rows
}

// kitchen is the page of the reader's own recipes and batches (FR-092). There is a list of those that do not
// go on it.
func (b *Book) kitchen() leaves.Leaf {
	const each, low, most = 5, 110, 160
	part := func(sort, right, none string) []leaves.Block {
		of, all := b.mine.SortOf(sort), b.mine.All(sort)
		if len(all) == 0 {
			return []leaves.Block{bar(capital(of.Many), ""), says(none)}
		}
		out := []leaves.Block{bar(capital(of.Many), right), leaves.Entries{Rows: b.yields(all[:min(len(all), each)]), Low: low, Most: most}}
		if len(all) > each {
			out = append(out, leaves.See{Ways: []leaves.Button{way("All "+count(len(all), of.Many), Mine, eachView, sort)}})
		}
		return out
	}
	tell := []leaves.Block{says("A copy of a recipe held here is yours to change; the one held here stays as it is."), says("A batch keeps the recipe as it was on the day.")}
	recipes, batches := part(MyRecipe, "how much each makes", "There is none yet."), part(MyBatch, "pieces", "None was made yet.")
	out := b.mine.Leaf("My recipes and batches", "", leaves.Button{}, b.begins("New recipe", MyRecipe), b.mine.Copying(), b.begins("New batch", MyBatch))
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(recipes, tell)}, {Share: 1, Blocks: batches}}
	out.Tall = flat(recipes, batches, tell)
	return out
}

// batch is the page of one: what was measured, the recipe on that day and how it came out (FR-092).
func (b *Book) batch(e record.Entry) leaves.Leaf {
	const nameMost, low, nextMost = 220, 230, 250
	sort := b.mine.SortOf(MyBatch)
	went := []leaves.Block{bar("The recipe on that day", ""), says("Nothing is written down yet of what went in.")}
	var foot []leaves.Button
	if len(e.Lines) > 0 {
		went[1] = says(diary.SaysLines(e))
		foot = append(foot, b.seen("What it cost", e, diary.CostView))
	}
	went = append(went, leaves.See{Ways: []leaves.Button{b.seen("What went in", e, diary.LinesView)}})
	if len(b.mine.All(MyBatch)) > 1 {
		foot = append(foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyBatch, figure(e.No)))})
	}
	wrote := sort.Some(outcome, next)
	name := []leaves.Block{b.mine.Pen(e, itsName, 0, nameMost)}
	lines := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Rows: b.mine.Asked(e, sort.Some(measuredOf...)...)}}
	came := []leaves.Block{b.mine.Pen(e, wrote[0], low, 0), b.mine.Pen(e, wrote[1], 0, nextMost), b.mine.Rating(e)}
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, came)}, {Share: 1, Blocks: flat(lines, went)}}
	out.Tall = flat(name, lines, went, came)
	return out
}
