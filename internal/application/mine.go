package application

import (
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/lands"
)

// The sorts of what the reader writes down.
const (
	MyTasting = "tasting"
	MyBlind   = "blind"
	MyRecipe  = "recipe"
	MyBatch   = "batch"
)

// The views of My chocolate beside those that every diary has; one of an entry is named by its sort.
const (
	tastedView  = "tasted"
	marksView   = "marks"
	sideView    = "side"
	wheelsView  = "wheels"
	whereView   = "where"
	untriedView = "untried"
	kitchenView = "kitchen"
	eachView    = "each" // all the entries of one sort
)

// The fields of a tasting, then those of a batch.
const (
	maker  = "maker"
	ofKind = "kind"
	origin = "origin"
	cocoa  = "cocoa"
	lot    = "lot"
	on     = "on"
	taste  = "taste"

	outcome = "outcome"
	next    = "next"
	shine   = "shine"
	snap    = "snap"
)

// byHand are fields that a pen writes; each tells how something came out.
func byHand(names ...[2]string) (out []record.Field) {
	for _, n := range names {
		out = append(out, record.Field{ID: n[0], Name: n[1], Outcome: true})
	}
	return out
}

// degrees is a temperature that chocolate is worked at.
func degrees(id, name string) record.Field {
	const least, most = 5, 120
	return record.Field{ID: id, Name: name, Kind: record.Figure, Unit: " °C", Least: least, Most: most, Outcome: true}
}

var (
	itsName = record.Field{ID: diary.Name, Name: "Its name"}
	pieces  = record.Field{ID: diary.Pieces, Name: "Pieces", Kind: record.Figure, Least: 1, Most: 10000}
	senses  = byHand([2]string{"look", "Look"}, [2]string{"snap", "Snap"}, [2]string{"melt", "Melt"}, [2]string{"aroma", "Aroma"}, [2]string{taste, "Taste"}, [2]string{"finish", "Finish"})

	mySorts = []diary.Sort{
		{ID: MyTasting, One: "tasting", Many: "tastings", Title: "A tasting", View: MyTasting, Rated: true, Marks: "Its taste words", File: "tastings.csv", Fields: append([]record.Field{
			itsName, {ID: maker, Name: "Its maker"},
			{ID: ofKind, Name: "Kind", Kind: record.Choice, Names: []string{"Dark", "Milk", "White", "Ruby", "Couverture", "Cocoa", "A drink", "Filled", notSure}},
			{ID: origin, Name: "Origin", Kind: record.Choice}, {ID: cocoa, Name: "Cocoa", Kind: record.Figure, Unit: "%", Most: 100}, {ID: lot, Name: "Lot", Kind: record.Short}, {ID: on, Name: "Tasted on", Kind: record.Day},
		}, senses...)},
		{ID: MyBlind, One: "blind tasting", Many: "blind tastings", Title: "Blind tasting", View: MyBlind, List: leaves.Place{View: eachView, ID: MyBlind}, Fields: chocolates()},
		{ID: MyRecipe, One: "recipe", Many: "recipes", Title: "My recipe", View: MyRecipe, List: leaves.Place{View: kitchenView}, File: "recipes.csv", Fields: []record.Field{itsName, {ID: diary.How, Name: "How it is made"}, pieces}},
		{ID: MyBatch, One: "batch", Many: "batches", Title: "My batch", View: MyBatch, List: leaves.Place{View: kitchenView}, Rated: true, File: "batches.csv", Fields: append([]record.Field{
			itsName, {ID: on, Name: "Made on", Kind: record.Day}, degrees("melted", "Melted to"), degrees("cooled", "Cooled to"), degrees("worked", "Worked at"), pieces,
			{ID: "weighed", Name: "Weighed in the end", Kind: record.Figure, Unit: " g", Most: 100000, Outcome: true},
			{ID: shine, Name: "Shine", Kind: record.Choice, Names: []string{"glossy", "satin", "dull", "streaked"}, Outcome: true},
			{ID: snap, Name: "Snap", Kind: record.Choice, Names: []string{"clean", "soft", "bends", "crumbles"}, Outcome: true},
		}, byHand([2]string{outcome, "How it came out"}, [2]string{next, "Next time"})...)},
	}
)

// notSure is what a reader chooses who looked and does not know.
const notSure = "Not known"

// growers are the countries of the last harvest by their names.
func (b *Book) growers() []lands.Row { return b.Lands.Grown(b.Lands.Last, lands.ByName) }

// diary is the reader's own pages.
func (b *Book) diary(keeps diary.Deps) *diary.Diary {
	names := []string{notSure}
	for _, r := range b.growers() {
		names = append(names, r.Land.Name)
	}
	const wide, tall, each, low, most = 4, 3, 36, 60, 116
	const fewLow, fewMost = 120, 230 // the height of a row where there are few
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Subject: Mine, Sorts: mySorts, Covers: func(e record.Entry) string { return b.covers(e) }, Place: stands,
		Choosing: map[string]diary.Choosing{
			ofKind: {Title: "Its kind", Wide: 3, Tall: 2, Low: fewLow, Most: fewMost, Under: append([]leaves.Block{says("The kind is what the wrapper says. InkCacao does not judge it.")}, b.pages.See("See also", "page/law", "kind/dark")...)},
			origin: {Title: "Its origin", Bar: "Countries that grow cacao", Credit: "Countries with a harvest in " + figure(b.Lands.Last) + ": " + fao + ".", Names: names, Wide: wide, Tall: tall, EachWide: each, EachTall: each, Low: low, Most: most, Other: true},
			shine:  {Title: "Its shine", Wide: 2, Tall: 2, Low: fewLow, Most: fewMost, Under: b.pages.See("See also", "page/bloom")},
			snap:   {Title: "Its snap", Wide: 2, Tall: 2, Low: fewLow, Most: fewMost, Under: b.pages.See("See also", "page/tempering")},
		},
		Recipes: diary.Recipes{Sort: MyRecipe, Batch: MyBatch, Held: b.heldRecipes(), Credit: cookbook, Begun: func(e record.Entry) record.Entry { return e }},
	}, keeps)
}

// stands is where each slot of an entry stands.
func stands(e record.Entry, slot string) leaves.Place {
	at := leaves.Place{View: e.Sort, ID: figure(e.No)}
	for _, f := range senses {
		if e.Sort == MyTasting && f.ID == slot {
			at.View = tastedView
		}
	}
	return at
}

// heldRecipes are those built in, to copy one of.
func (b *Book) heldRecipes() (out []diary.Held) {
	for _, r := range b.Almanac.Recipes.All() {
		to, _ := b.pages.Link(told.Ref(almanac.RecipeSort + "/" + r.ID))
		out = append(out, diary.Held{ID: r.ID, Name: r.Name, Under: r.Book, Lines: r.Amounts, Link: to.Link})
	}
	return out
}

// Unwrites has the notes of an entry that is deleted removed by what else knows of them, as the desk does.
func (b *Book) Unwrites(by func(key string) error) { b.mine.Unwrites(by) }

// Penned, Put and Keep are what the desk asks of pages that are written on.
func (b *Book) Penned(of leaves.Subject) bool { return b.mine.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)  { b.mine.Put(slot, w) }
func (b *Book) Keep() (says bool)             { return b.mine.Keep() }

// ours is a page of the reader's own.
func (b *Book) ours(at leaves.Link) (leaves.Leaf, bool) {
	if of, shared := b.mine.Shared(at); shared {
		return of, true
	}
	switch at.View {
	case "":
		return b.home(at), true
	case diary.PickView:
		return b.pick(at)
	case sideView:
		return b.sideBySide(at)
	case wheelsView:
		return b.wheels(at)
	case whereView:
		return b.whereFrom(at), true
	case untriedView:
		return b.untried(at), true
	case kitchenView:
		return b.kitchen(), true
	case eachView:
		return b.each(at)
	}
	e, has := b.mine.One(at.ID)
	switch {
	case !has:
		return leaves.Leaf{}, false
	case at.View == MyTasting && e.Sort == MyTasting:
		return b.tasting(e), true
	case at.View == tastedView && e.Sort == MyTasting:
		return b.tasted(e), true
	case at.View == marksView && e.Sort == MyTasting:
		return b.tasteWords(e), true
	case at.View == MyBlind && e.Sort == MyBlind:
		return b.blind(e), true
	case at.View == MyRecipe && e.Sort == MyRecipe:
		return b.mine.Recipe(e), true
	case at.View == MyBatch && e.Sort == MyBatch:
		return b.batch(e), true
	}
	return leaves.Leaf{}, false
}

// goes is a button to a page of My chocolate.
func (b *Book) goes(label, view, with string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, 0, with))}
}

// begins is a button that begins an entry of a sort.
func (b *Book) begins(label, sort string) leaves.Button {
	return leaves.Button{Label: label, Act: b.mine.Beginning(sort)}
}

// tastings are those whose names may be seen, the latest first.
func (b *Book) tastings() (out []record.Entry) {
	for _, e := range b.mine.All(MyTasting) {
		if b.covers(e) == "" {
			out = append(out, e)
		}
	}
	return out
}

// byRating has the best of the tastings first on the page My chocolate opens on.
const byRating = "rating"

// home is the page My chocolate opens on: the tastings with the way to all else (FR-090).
func (b *Book) home(at leaves.Link) leaves.Leaf {
	if b.mine.Empty() {
		ways := []leaves.Item{
			{Name: "A tasting", Under: "one chocolate: what it is and how it tasted", Act: b.mine.Beginning(MyTasting)},
			{Name: "A blind tasting", Under: "several pieces by number, their names covered", Act: b.mine.Beginning(MyBlind)},
			{Name: "A recipe", Under: "a copy of one held here or one of your own", Act: leaves.To(b.mine.Link(kitchenView, 0, ""))},
			{Name: "A batch", Under: "what you made, how warm it got, how it came out", Act: b.mine.Beginning(MyBatch)},
		}
		return b.mine.First(back(Workshop), ways, b.begins("New tasting", MyTasting), b.mine.Bringing())
	}
	const each = 6
	all, order, sort := b.tastings(), "latest first", b.goes("Sort by rating", "", byRating)
	if at.With == byRating {
		all, order, sort = diary.ByRating(all), "best first", b.goes("Sort by day", "", "")
	}
	out := b.mine.Leaf(subjects[Mine-1], "", back(Workshop), b.begins("New tasting", MyTasting), b.begins("Blind tasting", MyBlind), b.begins("New batch", MyBatch))
	if len(all) > 1 {
		out.Foot = append(out.Foot, sort)
	}
	part := leaves.PartOf(len(all), each, at.From)
	right := figure(len(all)) + ", " + order
	if part.Pages > 1 {
		right = figure(part.From+1) + " to " + figure(part.To) + " of " + right
	}
	list := []leaves.Block{bar("Tastings", right), leaves.Entries{Rows: b.mine.Kept(all[part.From:part.To], taste, b.mine.Opens)}}
	if len(all) == 0 {
		list = []leaves.Block{bar("Tastings", ""), says("There is none to show yet.")}
	}
	if b.mine.Lost() {
		list = append([]leaves.Block{diary.Loud(diary.NotRead)}, list...)
	}
	more, half := b.more(), 3
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	out.Wide = []leaves.Column{{Share: 1.9, Blocks: list}, {Share: 1, Blocks: []leaves.Block{bar("More of yours", ""), leaves.Items{Rows: more, Low: 100, Most: 170}}}}
	out.Tall = append(list[:len(list):len(list)], bar("More of yours", ""), pair(1, []leaves.Block{leaves.Items{Rows: more[:half], Low: 88}}, []leaves.Block{leaves.Items{Rows: more[half:], Low: 88}}))
	return out
}

// more are the ways from the page My chocolate opens on.
func (b *Book) more() []leaves.Item {
	so := func(sort, what string) string {
		n := len(b.mine.All(sort))
		if n == 0 {
			return "none yet"
		}
		return count(n, what)
	}
	to := func(view string) leaves.Act { return leaves.To(b.mine.Link(view, 0, "")) }
	return []leaves.Item{
		{Name: "My recipes", Under: so(MyRecipe, "of your own"), Act: to(kitchenView)},
		{Name: "My batches", Under: so(MyBatch, "made"), Act: to(kitchenView)},
		{Name: "Blind tastings", Under: so(MyBlind, "so far"), Act: leaves.To(leaves.At(Mine, eachView, MyBlind))},
		{Name: "Side by side", Under: "two or three entries", Act: leaves.To(b.mine.Picking(MyTasting, ""))},
		{Name: "Where from", Under: "a map of what you tasted", Act: to(whereView)},
		{Name: "A copy", Under: "out to files or in from them", Act: to(diary.CopyView)},
	}
}

// each is all the entries of a sort that has more than its page shows.
func (b *Book) each(at leaves.Link) (leaves.Leaf, bool) {
	sort := b.mine.SortOf(at.ID)
	if sort.ID == "" || sort.ID == MyTasting {
		return leaves.Leaf{}, false
	}
	if sort.ID == MyBlind {
		return b.blinds(at.From), true
	}
	const each = 9
	all := b.mine.All(sort.ID)
	part := leaves.PartOf(len(all), each, at.From)
	out := b.mine.Leaf("All my "+sort.Many, "", b.goes("Back to it", kitchenView, ""), b.begins("New "+sort.One, sort.ID))
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	return both(out, bar(capital(sort.Many), figure(len(all))), leaves.Entries{Rows: b.yields(all[part.From:part.To])}), len(all) > 0
}
