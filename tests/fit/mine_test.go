package fit

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"

	"inkcacao/internal/application"
	"inkcacao/internal/ui/shot"
	"inkcacao/testkit"
)

// The numbers of the first batch and the first tasting that wordy adds.
const firstMade, firstTasted = 2000, 3000

// longest is more than any line holds: what a reader types may be of any length.
var longest = ink.Words{Typed: strings.Repeat("WIDE WORDS ", 9)}

// everyWord is every taste word there is.
var everyWord = []string{"citrus", "berry", "dried fruit", "rose", "jasmine", "blossom", "almond", "hazelnut", "walnut", "coffee", "toast", "smoke", "honey", "toffee", "malt", "mushroom", "hay", "soil", "pepper", "cinnamon", "liquorice", "oak", "cedar", "tobacco"}

// wordy is a diary in which everything is as long as it gets: names that no line holds, every fact with its
// widest figure, every taste word, many ingredients and more entries than a page has.
func wordy(stage string) (all []record.Entry) {
	const each, tastings, lines = 8, 2, 13 // with those of the sample more than a page of each has room for
	for _, e := range shot.Tasted(stage) {
		for slot := range e.Words {
			e = e.Writing(slot, longest)
		}
		if e.Sort == application.MyTasting && len(e.Marks) == 0 {
			e.Marks = everyWord
		}
		all = append(all, e)
	}
	day := dates.Date{Year: 2026, Month: time.September, Day: 30}
	for i := range each {
		many := record.Entry{No: 1000 + i, Sort: application.MyRecipe, Day: day}.Writing(diary.Name, longest).Writing(diary.How, longest).With(diary.Pieces, "10000")
		for k := range max(1, lines-lines*i) { // the first holds them all
			many = many.Holding(k, record.Ingredient{Name: longest.Typed, Grams: "99999.9", Price: "9999.99"})
		}
		made := many
		made.No, made.Sort = firstMade+i, application.MyBatch
		for _, f := range [][2]string{{"melted", "119.5"}, {"cooled", "119.5"}, {"worked", "119.5"}, {"weighed", "99999.9"}, {"shine", "streaked"}, {"snap", "crumbles"}, {"on", "2026-09-30"}} {
			made = made.With(f[0], f[1])
		}
		tasted := record.Entry{No: firstTasted + i, Sort: application.MyTasting, Day: day, Rating: 5}.Writing(diary.Name, longest).Writing("taste", longest).With("origin", "Central African Republic").With("kind", "Couverture").With("cocoa", "100").With("lot", longest.Typed)
		if all = append(all, many, made); i < tastings {
			all = append(all, tasted)
		}
	}
	return all
}

// others says that a page puts entries side by side that are not the first few of their sort: each two or
// three of them would be a page.
func others(at leaves.Link) bool {
	const few = 3
	if at.With == "" || at.View != diary.PickView && at.View != "side" && at.View != "wheels" {
		return false
	}
	first := map[string]bool{}
	for _, sort := range [][]int{{shot.Dark, 2, shot.Peru}, {shot.Batch, shot.Batch + 1, shot.Batch + 2}, {firstMade, firstMade + 1, firstMade + 2}, {firstTasted, firstTasted + 1}} {
		for _, no := range sort[:min(few, len(sort))] {
			first[strconv.Itoa(no)] = true
		}
	}
	return slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool { return !first[no] })
}

// told leaves out what the first crawl looked at already: the pages one fact of an entry is entered on.
func told(at leaves.Link) bool {
	return others(at) || !slices.Contains([]string{"", application.MyBlind, application.MyTasting, "tasted", "marks", diary.PickView, "side", "wheels", "each", "where"}, at.View)
}

// FR-090 to FR-098: every page of the reader's own in both layouts, over a diary of some weeks with a blind
// tasting at each of its stages, then over one in which everything is as long as it gets.
func TestEveryPageOfMineFits(t *testing.T) {
	const least = 25
	for name, w := range map[string]struct {
		shot.Written
		leaves func(leaves.Link) bool
	}{
		"begun":           {shot.Written{All: shot.Tasted(""), Copies: shot.Copied()}, others},
		"numbered":        {shot.Written{All: shot.Tasted("numbered")}, told},
		"covered":         {shot.Written{All: shot.Tasted("covered")}, told},
		"shown":           {shot.Written{All: shot.Tasted("shown"), Bad: &diary.Broken{File: diary.EntriesFile, Where: "line 212", Found: "the end of the file", Wanted: "the rest of the entry"}, Copies: shot.Copied()}, others},
		"wordy":           {shot.Written{All: wordy("")}, others},
		"wordy, numbered": {shot.Written{All: wordy("numbered")}, told},
		"wordy, shown":    {shot.Written{All: wordy("shown")}, told},
	} {
		t.Run(name, func(t *testing.T) {
			leafkit.Crawl{Book: testkit.Over(testkit.Held(), w.Written), Name: application.Name, Motto: application.Motto, Kinds: []string{"Yours", "Sources"}, Least: least, Only: application.Mine, Leaves: w.leaves}.Everywhere(t)
		})
	}
}
