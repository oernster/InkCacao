package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// compares says that entries of a sort can stand side by side.
func compares(sort string) bool { return sort == MyTasting || sort == MyBatch }

// some is a page of some entries of a sort by their numbers.
func some(view, sort, numbers string) leaves.Link {
	return leaves.Link{Subject: Mine, Place: leaves.Place{View: view, ID: sort, With: numbers}}
}

// pick is the page that entries are chosen on to stand side by side (FR-094).
func (b *Book) pick(at leaves.Link) (leaves.Leaf, bool) {
	if !compares(at.ID) {
		return leaves.Leaf{}, false
	}
	all, shows, other := b.tastings(), taste, leaves.Button{Label: "Batches", Act: leaves.To(b.mine.Picking(MyBatch, ""))}
	if at.ID == MyBatch {
		all, shows, other = b.mine.All(MyBatch), outcome, leaves.Button{Label: "Tastings", Act: leaves.To(b.mine.Picking(MyTasting, ""))}
	}
	return b.mine.Pick(all, at.ID, at, shows, func(with string) leaves.Link { return some(sideView, at.ID, with) }, other), true
}

// together are entries that stand side by side, those whose names are covered left out.
func (b *Book) together(sort, numbers string) []record.Entry {
	return slices.DeleteFunc(b.mine.Chosen(sort, numbers), func(e record.Entry) bool { return b.covers(e) != "" })
}

func (b *Book) sideBySide(at leaves.Link) (leaves.Leaf, bool) {
	of := b.together(at.ID, at.With)
	if !compares(at.ID) || len(of) == 0 {
		return leaves.Leaf{}, false
	}
	sort := b.mine.SortOf(at.ID)
	facts, wrote := sort.Some(on, ofKind, origin, cocoa), senses
	if at.ID == MyBatch {
		facts, wrote = sort.Some(measuredOf...), sort.Some(outcome, next)
	}
	side := b.mine.Compare(of, false, facts...)
	side.Rows = append(side.Rows, b.mine.Compare(of, true, wrote...).Rows...)
	foot := []leaves.Button{{Label: "Choose others", Act: leaves.To(b.mine.Picking(at.ID, at.With))}}
	if slices.ContainsFunc(of, marked) {
		foot = append(foot, leaves.Button{Label: "The wheels", Act: leaves.To(some(wheelsView, at.ID, at.With))})
	}
	return both(b.mine.Leaf("Side by side", "", leaves.Button{}, foot...), side, says("What one of them lacks says so. An empty place is never taken for a no.")), true
}

// marked says that taste words were chosen for an entry.
func marked(e record.Entry) bool { return len(e.Marks) > 0 }

// wheels are the wheels of tastings side by side; one with no words chosen has none, which is said.
func (b *Book) wheels(at leaves.Link) (leaves.Leaf, bool) {
	const px, wide, tall = 38, 560, 360
	of := b.together(MyTasting, at.With)
	if at.ID != MyTasting || !slices.ContainsFunc(of, marked) {
		return leaves.Leaf{}, false
	}
	out := b.mine.Leaf("Wheels side by side", "One ring for each taste word chosen, three at the most.", leaves.Button{},
		leaves.Button{Label: "In words", Act: leaves.To(some(sideView, MyTasting, at.With))}, leaves.Button{Label: "Choose others", Act: leaves.To(b.mine.Picking(MyTasting, at.With))})
	bare := 0
	for _, e := range of {
		if !marked(e) {
			bare++
			continue
		}
		drawn := func(low int) []leaves.Block {
			return []leaves.Block{leaves.Bar{Title: b.mine.Called(e), Cut: true}, leaves.Draw{What: wheel(e.Marks, px), Low: low, Weight: 2}}
		}
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: drawn(wide)})
		out.Tall = append(out.Tall, drawn(tall)...)
	}
	if bare > 0 {
		out.Credit += " " + diary.Count(bare, "has none, so it has no wheel.", "have none, so they have no wheel.")
	}
	return out, true
}
