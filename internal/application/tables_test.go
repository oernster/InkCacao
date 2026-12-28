package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

// FR-004, C-8: every food table that a figure is taken from is named with its terms, on the page of the figure and
// in About these figures.
func TestEveryFoodTableHasItsTerms(t *testing.T) {
	t.Parallel()
	known := []string{"CC BY 4.0", "public domain", "Open Government Licence v3.0", "Open Government Licence Canada", "used with its source named"}
	// termed says whether a page names a table with terms after it.
	termed := func(table string, words []string) bool {
		return slices.ContainsFunc(words, func(w string) bool {
			return strings.Contains(w, table) && slices.ContainsFunc(known, func(k string) bool { return strings.Contains(w, ", "+k+".") })
		})
	}
	named := func(table string, of leaves.Subject) {
		if !slices.ContainsFunc(testkit.Book().Behind(of), func(w string) bool { return strings.Contains(w, table) }) {
			t.Errorf("About these figures does not name %s", table)
		}
	}
	var pages []string
	for i := range testkit.Book().Rack()["inside.table"].Most + 1 {
		pages = append(pages, page(t, at(application.Chocolate, "inside"), to("inside.table", i)).Words...)
	}
	for _, f := range testkit.Held().Almanac.Foods.All() {
		table := strings.TrimPrefix(f.Table, "Swiss ")
		named(table, application.Chocolate)
		if !termed(table, pages) {
			t.Errorf("What is in it gives no terms for %s", f.Table)
		}
	}
	for _, f := range testkit.Held().Figures {
		named(f.Table, application.Theobromine)
		if !termed(f.Table, page(t, leaves.At(application.Theobromine, "food", f.ID)).Words) {
			t.Errorf("%s gives no terms for %s", f.Food, f.Table)
		}
	}
}
