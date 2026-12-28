package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

// page is one of the app's own with some dials put.
func page(t *testing.T, at leaves.Link, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	b := testkit.Book()
	set := dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	of, has := b.Leaf(at, set)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// see is the page that a name in the data leads to.
func see(t *testing.T, ref string) leafkit.Page {
	t.Helper()
	return page(t, leads(ref))
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	said := p.Says()
	for _, w := range want {
		if !strings.Contains(said, w) {
			t.Errorf("%q is not in: %.900s", w, said)
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(p.Says(), w) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// goes says which of some things a page has no way to.
func goes(t *testing.T, p leafkit.Page, to ...string) {
	t.Helper()
	for _, ref := range to {
		link := leads(ref)
		if link.Subject == 0 || !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Goes && a.Link == link }) {
			t.Errorf("no way to %s from: %.300s", ref, p.Says())
		}
	}
}

// ids are the IDs of the things of a sort.
func ids(sort string) (out []string) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort {
			out = append(out, one.ID)
		}
	}
	return out
}

// every is each row of a list, page by page.
func every(t *testing.T, at leaves.Link) (out []leafkit.Page) {
	t.Helper()
	for {
		of, has := testkit.Book().Leaf(at, nil)
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		out = append(out, leafkit.Of(of))
		if of.Listing.Tall == 0 || at.From+of.Listing.Tall >= of.Listing.Rows {
			return out
		}
		at.From += of.Listing.Tall
	}
}

const leastPages = 1000

// FR-004, FR-005, FR-018, FR-020, FR-021, FR-081, NFR-COLOUR-001: every page that a tap leads to is there and is told by somebody, each dial of
// it at its least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: testkit.Book(), Least: leastPages}.Everywhere(t)
}

// FR-001, FR-019: eleven subjects under what is of the day, which is another one every day until each has come once.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	front := testkit.Book().Front()
	if len(front.Tiles) != 11 || len(testkit.Book().Subjects()) != 11 {
		t.Errorf("%d tiles", len(front.Tiles))
	}
	for i, tile := range front.Tiles {
		if tile.Name != testkit.Book().Subjects()[i] || tile.Count == "" || tile.Draw == nil {
			t.Errorf("the tile %d is %q, %q", i, tile.Name, tile.Count)
		}
	}
	holds(t, leafkit.Of(front), "57 countries", "41 species", "13 steps", "119 moments", "103 recipes", "FAO")
	if front.Picture.Key == "" {
		t.Error("the thing of the day has no photograph")
	}
	if again := testkit.Book().Front(); again.Name != front.Name {
		t.Errorf("one day has %q and %q", front.Name, again.Name)
	}
	days := testkit.Fronts()
	seen := map[leaves.Link]bool{}
	for i, f := range days {
		if f.Picture.Key == "" || seen[f.Link] {
			t.Errorf("after %d days %s comes again or has no photograph", i, f.Name)
		}
		seen[f.Link] = true
	}
	if len(days) == 0 || !seen[front.Link] {
		t.Errorf("%d days without %s", len(days), front.Name)
	}
}

// FR-014, FR-018: what Find finds: other names as well.
func TestFindsByOtherNames(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"liquor": "product/liquor", "gianduia": "kind/gianduja", "nib": "product/nibs"} {
		link := leads(want)
		found := false
		for _, e := range testkit.Book().Entries(link.Subject) {
			if e.Link != link {
				continue
			}
			for _, called := range append(slices.Clone(e.Also), e.Name, e.Under) {
				for _, w := range strings.Fields(strings.ToLower(called)) {
					found = found || strings.HasPrefix(w, name)
				}
			}
		}
		if !found {
			t.Errorf("%q does not find %s", name, want)
		}
	}
}

// FR-012, FR-016: a page about one thing has its article and its notes; a list has neither.
func TestArticlesAndNotes(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	one, _ := b.Leaf(leads("drink/champurrado"), nil)
	if one.Article == "" || one.Matter.Key == "" {
		t.Errorf("a drink has the article %q and the notes %v", one.Article, one.Matter)
	}
	list, _ := b.Leaf(at(application.Drinks, "old"), nil)
	if list.Article != "" || list.Matter.Key != "" || b.NotFor() == "" {
		t.Errorf("a list has the article %q and the notes %v", list.Article, list.Matter)
	}
	steps := see(t, "step/s-ferment")
	if _, has := steps.Ways["Read about it"]; has {
		t.Error("a step without an article offers one")
	}
}

// FR-021: what there is not has no page.
func TestNoSuchPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for i := range b.Subjects() {
		for _, view := range []string{"none", "country", "place", "protected", "part", "cluster", "oldname", "variety", "species", "genus", "pest", "step", "machine", "kind", "product", "sweet", "law", "drink", "form", "group", "principle", "molecule",
			"study", "table", "food", "told", "tool", "technique", "fault", "recipe", "recipes-of", "of", "custom", "moment", "person", "patent"} {
			if _, has := b.Leaf(leaves.At(leaves.Subject(i+1), view, "none"), nil); has {
				t.Errorf("%s has a %s called none", b.Subjects()[i], view)
			}
		}
	}
	if _, has := b.Leaf(leaves.At(application.Pod, "machine", "bloom"), nil); has { // a drawing of no machine
		t.Error("bloom is a machine")
	}
	if _, has := b.Leaf(leaves.At(application.World, "figures", "none"), nil); has {
		t.Error("no country has figures")
	}
	if _, has := b.Leaf(leaves.Link{}, nil); has {
		t.Error("no subject has a page")
	}
	if to := b.Leads("page/none"); to.Subject != 0 {
		t.Errorf("a page there is not leads to %v", to)
	}
}

// FR-011, NFR-DIGITS-001: every sentence says whose it is.
func TestEverySentenceHasItsSource(t *testing.T) {
	t.Parallel()
	for _, one := range testkit.Held().Almanac.Things {
		for _, w := range one.Words {
			if w.From.Name == "" || w.From.Address == "" || w.From.Licence == "" {
				t.Errorf("%s/%s: %+v", one.Sort, one.ID, w.From)
			}
		}
	}
	for _, m := range testkit.Held().Almanac.Moments.All() {
		for _, w := range m.Words {
			if w.From.Address == "" || w.From.Licence == "" {
				t.Errorf("%s/%s: %+v", almanac.MomentSort, m.ID, w.From)
			}
		}
	}
}

// drawnWith is the page of a book over what is built in with something changed, for what the data has no case of.
func drawnWith(change func(*application.Held), at leaves.Link) string {
	h := testkit.Fresh()
	change(&h)
	of, has := application.New(h, func() dates.Date { return testkit.Today }).Leaf(at, nil)
	return fmt.Sprint(has, " ", leafkit.Of(of).Says())
}
