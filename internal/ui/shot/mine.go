package shot

import (
	"errors"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkcacao/internal/application"
)

// Written is what the pages of My chocolate are drawn over: some entries, the copies there are and how the
// tablet fails, where it does.
type Written struct {
	All     []record.Entry
	Copies  map[string][]record.Entry
	Bad     *diary.Broken
	Err     error // of writing
	ReadErr error
}

// copiesIn is the folder that copies are said to be in.
const copiesIn = "/home/root/inkcacao-journal"

// Keeps is what keeps a diary for as long as the pictures are drawn.
func (w Written) Keeps(today func() dates.Date, log logging.Logger) diary.Deps {
	return diary.Deps{
		Store: &shots.Entries{All: slices.Clone(w.All), Err: w.Err, ReadErr: w.ReadErr}, Books: &shots.Notebooks{},
		Copies: &shots.Copies{In: copiesIn, Kept: maps.Clone(w.Copies), Bad: w.Bad}, Today: today, Log: log,
	}
}

// Over is the app with a diary that holds what was written.
func Over(held application.Held, w Written, today func() dates.Date, log logging.Logger) *application.Book {
	return application.New(held, w.Keeps(today, log), rand.Perm)
}

// The numbers of the entries of Sample that a drawing is of.
const (
	Dark   = 1
	Peru   = 3
	Gift   = 6
	Recipe = 7
	Batch  = 9
	Blind  = 12
)

func typed(words string) ink.Words { return ink.Words{Typed: words} }

func on(no int, sort string, month time.Month, day int, name ink.Words) record.Entry {
	return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: month, Day: day}}.Writing(diary.Name, name)
}

func with(e record.Entry, facts ...string) record.Entry {
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

func told(e record.Entry, slots ...string) record.Entry {
	for i := 0; i < len(slots); i += 2 {
		e = e.Writing(slots[i], shots.ByHand(slots[i+1]))
	}
	return e
}

func marked(e record.Entry, words ...string) record.Entry {
	for _, w := range words {
		e = e.Marked(w)
	}
	return e
}

func holding(e record.Entry, of ...record.Ingredient) record.Entry {
	for i, one := range of {
		e = e.Holding(i, one)
	}
	return e
}

var truffles = []record.Ingredient{{Name: "Dark chocolate", Grams: "300", Price: "12"}, {Name: "Cream", Grams: "150", Price: "5"}, {Name: "Butter", Grams: "30", Price: "9"}, {Name: "Cocoa powder", Grams: "20"}}

// Sample is a diary of some weeks.
func Sample() []record.Entry {
	const dec, nov = time.December, time.November
	tasting := func(no int, month time.Month, day, rating int, name ink.Words, taste string) record.Entry {
		return told(on(no, application.MyTasting, month, day, name), "taste", taste).Rated(rating)
	}
	return []record.Entry{
		marked(with(told(tasting(Dark, dec, 27, 5, typed("Madagascar 70%"), "berries, then honey"), "maker", "from the market", "look", "deep brown, shiny", "snap", "clean and loud", "melt", "slow, very smooth", "aroma", "warm bread, fruit", "finish", "long, a little sour"),
			"kind", "Dark", "origin", "Madagascar", "cocoa", "70", "on", "2026-12-27"), "berry", "citrus", "almond", "honey", "coffee"),
		with(tasting(2, dec, 26, 3, shots.ByHand("the corner shop bar"), "sweet, melts fast"), "kind", "Milk"),
		marked(with(told(tasting(Peru, dec, 20, 4, typed("Peru 75%"), "nutty, a little smoke"), "look", "matt, dark", "snap", "clean", "melt", "slow", "aroma", "nuts"),
			"kind", "Dark", "origin", "Peru", "cocoa", "75", "on", "2026-12-20"), "walnut", "hazelnut", "smoke"),
		with(tasting(4, dec, 14, 4, typed("Milk with sea salt"), "caramel and salt"), "kind", "Milk"),
		with(tasting(5, dec, 6, 4, typed("Ghana 65%"), "plain, warm, very good"), "kind", "Dark", "origin", "Ghana", "cocoa", "65"),
		tasting(Gift, nov, 29, leaves.NoRating, shots.ByHand("a gift"), "no label left"),
		holding(with(on(Recipe, application.MyRecipe, dec, 17, typed("My truffles")).Writing(diary.How, shots.ByHand("warm the cream, pour it on,", "stir from the middle, cool,", "roll in cocoa")), diary.Pieces, "40", diary.FromHeld, "truffles"), truffles...),
		holding(with(on(8, application.MyRecipe, dec, 8, typed("Orange bark")), diary.Pieces, "24"), record.Ingredient{Name: "Dark chocolate", Grams: "300"}, record.Ingredient{Name: "Orange peel", Grams: "20"}),
		holding(told(with(on(Batch, application.MyBatch, dec, 24, typed("My truffles, third go")).Linked(diary.OfRecipe, Recipe).Rated(4), "on", "2026-12-24", "melted", "45", "cooled", "27", "worked", "31.5", diary.Pieces, "40", "weighed", "472", "shine", "glossy", "snap", "clean"),
			"next", "more cream").Writing("outcome", shots.ByHand("glossy, a clean snap,", "the centre a little firm")), truffles...),
		with(on(10, application.MyBatch, dec, 18, typed("Orange bark")), diary.Pieces, "24"),
		with(on(11, application.MyBatch, dec, 10, typed("My truffles, second go")), diary.Pieces, "36"),
	}
}

// Stages of a blind tasting as its entry says them.
const (
	naming   = ""
	numbered = "numbered"
	covered  = "covered"
	shown    = "shown"
)

// Tasted is Sample with a blind tasting that has come so far.
func Tasted(stage string) []record.Entry {
	const first = Blind + 1
	names := []ink.Words{typed("Madagascar 70%"), shots.ByHand("the corner shop bar"), typed("Peru 75%"), typed("Ghana 65%")}
	of := record.Entry{No: Blind, Sort: application.MyBlind, Day: dates.Date{Year: 2026, Month: time.December, Day: 27}}.With("stage", stage)
	for i, name := range names {
		of = of.Writing(string(rune('a'+i)), name)
	}
	if stage != naming {
		of = of.With("order", "2,0,3,1")
	}
	out := Sample()
	if stage == covered || stage == shown {
		tasted := []struct {
			name, rating int
			taste        string
		}{{2, 4, "nuts and smoke"}, {0, 5, "bright, like berries"}, {3, 4, "plain and warm"}, {1, leaves.NoRating, ""}}
		for i, t := range tasted {
			n := strconv.Itoa(i + 1)
			one := on(first+i, application.MyTasting, time.December, 27, names[t.name]).With("number", n).Linked("blind", Blind).Rated(t.rating)
			if t.taste != "" {
				one = told(one, "taste", t.taste)
			}
			if stage == shown && t.taste == "" {
				one = told(one, "taste", "sweet, thin").Rated(3)
			}
			of = of.Linked(n, one.No)
			out = append(out, one)
		}
	}
	return append(out, of)
}

// Copied is a copy that has more than Sample, with one tasting written otherwise.
func Copied() map[string][]record.Entry {
	const dec = time.December
	all := Sample()
	all[Peru-1] = all[Peru-1].Rated(2)
	return map[string][]record.Entry{"2026-12-28": append(all, on(20, application.MyTasting, dec, 28, typed("Ecuador 80%")).Rated(3), on(21, application.MyBatch, dec, 28, typed("Bark with almonds")))}
}

// errFull is what a tablet answers that has no room.
var errFull = errors.New("no space left on device")

// mine are the screens of My chocolate that were drawn before they were written.
func mine() []Screen {
	at := func(view string, no int, with string) leaves.Link {
		to := leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, With: with}}
		if no > 0 {
			to.ID = strconv.Itoa(no)
		}
		return to
	}
	some := func(view string) leaves.Link {
		to := at(view, 0, "1,3,6")
		to.ID = application.MyTasting
		return to
	}
	sample, tap := &Written{All: Sample()}, func(label string) []string { return []string{label} }
	blind := func(stage string) *Written { return &Written{All: Tasted(stage)} }
	return []Screen{
		{Name: "mine", At: at("", 0, ""), Over: blind(covered)}, {Name: "mine-empty", At: at("", 0, ""), Over: &Written{}},
		{Name: "tasting", At: at("tasting", Dark, ""), Over: sample}, {Name: "tasted", At: at("tasted", Dark, ""), Over: sample}, {Name: "words", At: at("marks", Dark, ""), Over: sample},
		{Name: "its-kind", At: at(diary.ChoiceView, Dark, "kind"), Over: sample}, {Name: "its-origin", At: at(diary.ChoiceView, Dark, "origin"), Over: sample}, {Name: "type", At: at(diary.TypeView, Dark, diary.Name), Over: sample},
		{Name: "blind-new", At: at("blind", Blind, ""), Over: blind(naming)}, {Name: "blind-set", At: at("blind", Blind, ""), Over: blind(numbered)}, {Name: "blind", At: at("blind", Blind, ""), Over: blind(covered)}, {Name: "blind-shown", At: at("blind", Blind, ""), Over: blind(shown)},
		{Name: "my-recipes", At: at("kitchen", 0, ""), Over: sample}, {Name: "my-recipe", At: at("recipe", Recipe, ""), Over: sample}, {Name: "batch", At: at("batch", Batch, ""), Over: sample}, {Name: "cost", At: at(diary.CostView, Batch, ""), Over: sample},
		{Name: "pick", At: some(diary.PickView), Over: sample}, {Name: "side", At: some("side"), Over: sample}, {Name: "wheels", At: some("wheels"), Over: sample}, {Name: "where", At: at("where", 0, ""), Over: sample},
		{Name: "copy", At: at(diary.CopyView, 0, ""), Over: &Written{All: Sample(), Copies: Copied()}}, {Name: "copy-in", At: at(diary.CopyView, 0, ""), Taps: tap("Bring a copy in"), Over: &Written{All: Sample(), Copies: Copied()}},
		{Name: "copy-fault", At: at(diary.CopyView, 0, ""), Taps: tap("Bring a copy in"), Over: &Written{All: Sample(), Copies: Copied(), Bad: &diary.Broken{File: diary.EntriesFile, Where: "line 212", Found: "the end of the file", Wanted: "the rest of the entry"}}},
		{Name: "remove", At: at("tasting", Dark, ""), Taps: tap("Delete"), Over: sample}, {Name: "not-saved", At: at("marks", Dark, ""), Taps: tap("Clear them all"), Over: &Written{All: Sample(), Err: errFull}},
	}
}
