package application_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

var errFull = errors.New("the disk is full")

// reads is a reader on the page My chocolate opens on, over some entries.
func reads(t *testing.T, all ...record.Entry) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: testkit.With(all...), At: at(application.Mine, "")}
}

// of is a page of an entry or of some of a sort.
func of(view, id, with string) leaves.Link {
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// The pictures are drawn over entries of the sorts the app has with fields those sorts have.
func TestTheSampleIsOfTheApp(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Tasted("shown")...)
	for _, e := range testkit.Tasted("shown") {
		r.At = of(e.Sort, fmt.Sprint(e.No), "")
		r.Leaf()
	}
	r.At = of("tasting", fmt.Sprint(testkit.Dark), "")
	r.Sees("Madagascar 70%", "Dark", "70%", "27 December 2026", "berry, citrus, almond, honey and coffee").Misses("Tasted blind")
	r.At = of("batch", fmt.Sprint(testkit.Batch), "")
	r.Sees("45 °C", "27 °C", "31.5 °C", "472 g", "glossy", "clean", "Dark chocolate 300 g").Misses("not written down")
}

// FR-090: a tasting from the first tap to its place in the list; every fact may stay empty.
func TestATastingIsWrittenDown(t *testing.T) {
	t.Parallel()
	r := reads(t)
	r.Sees("Nothing written down yet").Tap("New tasting").Sees("No words chosen yet.")
	r.Tap("Its name").Types("DARK ONE").Rates(4).Tap("Kind", "Dark", "Done", "Cocoa")
	r.Types("70").Tap("Lot").Types("L 12").Sees("DARK ONE", "70%", "L 12").Misses("About ")
	r.Tap("Origin", "Ghana").Sees("Ghana").Tap("About Ghana").Sees("Ghana", "tonnes")

	r.At = at(application.Mine, "")
	r.Sees("DARK ONE", "1, latest first").Misses("Sort by rating")
	r.Tap("DARK ONE", "How it tasted").Writes("Taste", testkit.ByHand("nuts")).Tap("Taste words", "almond", "smoke").Sees("Nutty 1", "Roasted 1")
	r.Tap("smoke").Misses("Roasted 1").Tap("Clear them all").Misses("Nutty 1", "Clear them all").Tap("berry", "Done").Sees("berry")
}

// FR-090: the best first or the latest; those that have no rating come last.
func TestTastingsAreSorted(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Sample()...)
	order := func() string {
		var out []string
		for _, w := range leafkit.Of(r.Leaf()).Words {
			if slices.Contains([]string{"Madagascar 70%", "Peru 75%", "Milk with sea salt", "Ghana 65%"}, w) && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
		return strings.Join(out, ", ")
	}
	r.Sees("6, latest first")
	if got := order(); got != "Madagascar 70%, Peru 75%, Milk with sea salt, Ghana 65%" {
		t.Errorf("by day: %s", got)
	}
	if r.Tap("Sort by rating").Sees("6, best first"); !strings.HasPrefix(order(), "Madagascar 70%, ") {
		t.Errorf("by rating: %s", order())
	}
	r.Tap("Sort by day").Sees("latest first")
}

// FR-091: a blind tasting from the names to the numbers, to the helper, under cover and out again.
func TestABlindTasting(t *testing.T) {
	t.Parallel()
	r := reads(t)
	r.Tap("A blind tasting").Sees("Chocolate D", "2 to 6").Misses("Chocolate E")
	r.Tap("Chocolate A").Types("PERU").Tap("Chocolate B").Types("GHANA")
	r.Tap("Give them numbers").Sees("For your helper only", "PERU", "GHANA", "Chocolate C", "Chocolate D").Tap("Other numbers").Sees("PERU")
	r.Tap("Cover the names").Sees("name covered", "no rating yet").Misses("PERU", "GHANA")
	blind := r.At

	r.At = at(application.Mine, "")
	r.Sees("There is none to show yet.", "1 so far").Misses("Number 1", "PERU").Tap("Blind tastings").Sees("4 chocolates, the names are covered")
	for i := range 4 {
		r.At = blind
		r.Sees("name covered").Misses("PERU", "GHANA")
		r.At = ways(t, r, "tasting")[i]
		r.Sees(fmt.Sprintf("Number %d", i+1), "its name is covered", fmt.Sprintf("Tasted blind, as number %d.", i+1)).Misses("PERU", "GHANA", "Its name ")
		r.Rates(i + 1)
	}
	r.At = blind
	r.Sees("The names", "PERU", "GHANA").Misses("name covered", "Show the names").Tap("Side by side").Sees("PERU", "GHANA")
	r.At = blind
	r.Tap("Taste them again").Sees("New blind tasting", "PERU", "GHANA")
	r.At = of("each", application.MyBlind, "")
	r.Sees("the names show", "not begun yet")
}

// ways are the pages of a view that a page leads to.
func ways(t *testing.T, r *leafkit.Reader, view string) (out []leaves.Link) {
	t.Helper()
	for _, a := range leafkit.Of(r.Leaf()).Acts {
		if a.Kind == leaves.Goes && a.Link.View == view && !slices.Contains(out, a.Link) {
			out = append(out, a.Link)
		}
	}
	return out
}

// FR-091: names that are asked for show with ratings still to come; the entry says how many chocolates it has.
func TestTheNamesShowWhenAskedFor(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Tasted("covered")...)
	r.At = of("blind", fmt.Sprint(testkit.Blind), "")
	r.Sees("name covered", "no rating yet").Misses("Peru 75%").Tap("Show the names").Sees("Peru 75%", "no rating yet")
	r.At = of("each", application.MyBlind, "")
	r.Sees("the names show")

	numbered := reads(t, testkit.Tasted("numbered")...)
	numbered.At = of("each", application.MyBlind, "")
	numbered.Sees("ready for a helper")
}

// A blind tasting has from two to six chocolates, whatever its entry says; one whose tastings were deleted says
// so.
func TestHowManyAreTastedBlind(t *testing.T) {
	t.Parallel()
	blind := func(facts ...string) record.Entry {
		e := record.Entry{No: 1, Sort: application.MyBlind, Day: testkit.Today}
		for i := 0; i < len(facts); i += 2 {
			e = e.With(facts[i], facts[i+1])
		}
		return e
	}
	for many, last := range map[string]string{"1": "Chocolate B", "2": "Chocolate B", "5": "Chocolate E", "6": "Chocolate F", "99": "Chocolate F", "some": "Chocolate D"} {
		r := reads(t, blind("many", many))
		r.At = of("blind", "1", "")
		r.Sees(last).Misses("Chocolate " + string(last[len(last)-1]+1))
	}
	r := reads(t, blind())
	r.At = of("blind", "1", "")
	r.Tap("Chocolates down").Misses("Chocolate D").Tap("Chocolates up", "Chocolates up").Sees("Chocolate E")
	r = reads(t, blind("many", "6", "stage", "numbered", "order", "5,x,9,-1,0"))
	r.At = of("blind", "1", "")
	r.Sees("Chocolate F", "Chocolate A").Misses("Chocolate B")
	r = reads(t, blind("many", "6"))
	r.At = of("blind", "1", "")
	r.Tap("Give them numbers").Sees("Chocolate F")
	r = reads(t, blind("stage", "covered"))
	r.At = of("blind", "1", "")
	r.Sees("None of its tastings is here any more.")
}

// FR-092: every recipe that is built in may be copied; the copy is told as begun from it.
func TestEveryRecipeIsCopied(t *testing.T) {
	t.Parallel()
	for _, held := range testkit.Held().Almanac.Recipes.All() {
		r := reads(t)
		r.At = of(diary.HeldView, "", "")
		for r.At.From = 0; r.At.From < len(testkit.Held().Almanac.Recipes.All()); r.At.From++ {
			if r.Offers(held.Name) {
				break
			}
		}
		r.Tap(held.Name).Sees("My recipe", "Begun from ")
		r.At = of("kitchen", "", "")
		r.Sees("begun from ")
	}
}

// FR-092: recipes and batches stand on one page, the rest on lists of their own.
func TestMyRecipesAndBatches(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Sample()...)
	r.Tap("My recipes").Sees("begun from Chocolate truffles", "your own from the start", "500 g", "320 g", "40", "24 December 2026").Misses("All ")
	r.Tap("My truffles", "Make a batch").Sees("My batch", "Dark chocolate 300 g")
	r.Tap("Shine", "glossy", "Done", "Snap", "clean", "Done").Sees("glossy", "clean").Tap("What it cost").Sees("4.62")

	none := reads(t, testkit.Sample()[0])
	none.Sees("none yet").Tap("My batches").Sees("There is none yet.", "None was made yet.").Tap("New batch").Sees("Nothing is written down yet of what went in.").Misses("What it cost", "Side by side")

	many := testkit.Sample()
	for i := range 12 {
		many = append(many, record.Entry{No: 100 + i, Sort: application.MyBatch, Day: testkit.Today}.Writing(diary.Name, ink.Words{Typed: fmt.Sprintf("Go %d", i)}))
	}
	long := reads(t, many...)
	long.Tap("My batches", "All 15 batches").Sees("All my batches", "Go 11").Tap("Back to it").Sees("My recipes and batches")
}

// FR-094: two or three side by side in words and as wheels; what one lacks is said.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Sample()...)
	r.Tap("Side by side", "Madagascar 70%", "Peru 75%", "Milk with sea salt").Sees("3 chosen").Tap("Put them side by side").Sees("Madagascar 70%", "Peru 75%", "70%", "75%")
	r.Tap("The wheels").Sees("Fruity 2", "Nutty 2", "1 has none").Tap("In words", "Choose others", "Batches")
	r.Tap("My truffles, third go", "Orange bark", "Put them side by side").Sees("Melted to", "45 °C", "Next time").Misses("The wheels").Tap("Choose others", "Tastings").Sees("Madagascar 70%")

	plain := reads(t, testkit.Sample()...)
	plain.At = of("side", application.MyTasting, "2,4")
	plain.Sees("Milk with sea salt").Misses("The wheels")
	plain.At = of("wheels", application.MyTasting, "1,3")
	plain.Sees("Fruity 2").Misses("no wheel")
}

// Where the cacao grew: the countries tasted, those still to come and the tastings that name none.
func TestWhereFrom(t *testing.T) {
	t.Parallel()
	r := reads(t, testkit.Sample()...)
	r.Tap("Where from").Sees("Madagascar", "1 tasting", "3 tastings do not say where the cacao grew.").Tap("Not tasted yet").Sees("Brazil", "Belize").Misses("Ghana")
	r.Tap("Where from", "Ghana").Sees("Ghana")

	second := testkit.Sample()[4]
	second.No = 50
	r = reads(t, second, testkit.Sample()[4], testkit.Sample()[0])
	r.Tap("Where from").Sees("2 tastings").Misses("not say where")
	r = reads(t, testkit.Sample()[5])
	r.Tap("Where from").Sees("No tasting names a country yet.")
}

// FR-095 to FR-098: a copy, one that cannot be read, a loss and a tablet that writes nothing are told by the
// shared diary; the app has them on its pages.
func TestWhatTheDiaryTells(t *testing.T) {
	t.Parallel()
	over := func(w testkit.Written) *leafkit.Reader {
		return &leafkit.Reader{TB: t, Book: testkit.Over(testkit.Held(), w), At: at(application.Mine, "")}
	}
	copied := over(testkit.Written{All: testkit.Sample(), Copies: testkit.Copied()})
	copied.Tap("A copy").Sees("/home/root/inkcacao-journal", "tastings.csv", "recipes.csv", "batches.csv").Tap("Bring a copy in").Sees("The copy of 28 December 2026", "Peru 75%, from the copy")
	over(testkit.Written{Copies: testkit.Copied(), Bad: &diary.Broken{File: diary.EntriesFile}}).Tap("Bring a copy in").Sees("This copy is not whole")
	full := over(testkit.Written{All: testkit.Sample(), Err: errFull})
	full.Tap("Madagascar 70%").Rates(1).Sees("This could not be saved", "Madagascar 70%")
	lost := over(testkit.Written{ReadErr: errFull, Err: errFull})
	lost.Tap("New tasting").Rates(2).Tap("Go back to it")
	lost.At = at(application.Mine, "")
	lost.Sees(diary.NotRead)
}

// Pages that are of no entry or of one of another sort are none.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	b := testkit.With(testkit.Sample()...)
	for _, to := range []leaves.Link{
		of("tasting", "99", ""), of("tasting", "7", ""), of("tasted", "7", ""), of("marks", "9", ""), of("blind", "1", ""), of("recipe", "1", ""), of("batch", "1", ""), of("nothing", "1", ""),
		of("side", application.MyRecipe, "7,8"), of("side", application.MyTasting, ""), of("wheels", application.MyBatch, "9"), of("wheels", application.MyTasting, "2"), of(diary.PickView, application.MyRecipe, ""), of("each", "", ""), of("each", application.MyTasting, ""),
	} {
		if _, has := b.Leaf(to, nil); has {
			t.Errorf("%v is a page", to)
		}
	}
	if !b.Penned(application.Mine) || b.Penned(application.World) {
		t.Error("the pen writes on the wrong pages")
	}
}

// Notes go with their entry by way of whoever else knows of them.
func TestTheNotesGoWithTheEntry(t *testing.T) {
	t.Parallel()
	b := testkit.With(testkit.Sample()...)
	gone := ""
	b.Unwrites(func(key string) error { gone = key; return nil })
	r := &leafkit.Reader{TB: t, Book: b, At: of("tasting", "1", "")}
	key := ""
	for _, e := range b.Entries(application.Mine) {
		if e.Link == r.At {
			key = e.Key
		}
	}
	if r.Tap("Delete", "Yes, delete it").Misses("Madagascar 70%"); gone != key || key == "" {
		t.Errorf("%q went, not %q", gone, key)
	}
}

// Every page of My chocolate that a tap leads to is there, however full it is.
func TestEveryPageOfMine(t *testing.T) {
	for _, stage := range []string{"", "numbered", "covered", "shown"} {
		t.Run("blind "+stage, func(t *testing.T) {
			leafkit.Walk{Book: testkit.With(testkit.Tasted(stage)...), Least: 1000}.Everywhere(t)
		})
	}
}
