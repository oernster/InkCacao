package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

// FR-042: four groups, with what is no chocolate by law in the last.
func TestTheKinds(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Chocolate, "")), "Kinds of chocolate", "From the bean", "Sweets made of it", "Not chocolate by law", "Compound coating")
	for _, one := range testkit.Held().Almanac.Things {
		if one.ID == "compound" && one.Group == "" {
			t.Error("compound coating is of no group")
		}
	}
	for _, sort := range []string{"kind", "product", "sweet", "law"} {
		for _, id := range ids(sort) {
			see(t, sort+"/"+id)
		}
	}
	for _, view := range []string{"kinds", "products", "sweets", "laws", "words", "foods", "tables"} {
		if len(page(t, at(application.Chocolate, view)).Acts) == 0 {
			t.Errorf("%s leads nowhere", view)
		}
	}
}

// FR-043: milk chocolate leads to its laws and to the person it is told of.
func TestOneKind(t *testing.T) {
	t.Parallel()
	milk := see(t, "kind/milk")
	holds(t, milk, "What the law asks for", "England", "United States")
	goes(t, milk, "law/england-milk-chocolate", "law/us-milk-chocolate", "person/peter")
}

// FR-044: each law on a row of its own, never one figure of two.
func TestWhatTheLawCallsChocolate(t *testing.T) {
	t.Parallel()
	where := map[string]bool{}
	for _, l := range testkit.Held().Laws {
		where[l.Where] = true
	}
	for _, w := range []string{"England", "European Union", "United States"} {
		if !where[w] {
			t.Errorf("no law of %s in %v", w, where)
		}
	}
	words := testkit.Book().Rack()["chocolate.word"].Most
	said := ""
	for i := range words + 1 {
		said += page(t, at(application.Chocolate, "word"), to("chocolate.word", i)).Says()
	}
	for _, w := range []string{"England", "European Union", "United States", "The two cannot stand on one scale", "at least 25%", "at least 10%"} {
		if !strings.Contains(said, w) {
			t.Errorf("no word of the law has %q", w)
		}
	}
}

// FR-045: the parts of a bar and its gap make 100 g; what the table does not give is said.
func TestWhatIsInIt(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Chocolate, "inside")), "the rest or not given", "A cocoa percentage alone tells neither sweetness nor quality", "USDA")
	lacks(t, page(t, at(application.Chocolate, "foods")), "Cream, 36% fat")
	parts := []string{"fat", "sugars", "fibre", "protein", "water"}
	const over = "The parts of some foods add up to a little over 100 g"
	above := map[string]bool{}
	for _, f := range testkit.Held().Almanac.Foods.All() {
		sum := 0.0
		for _, part := range parts {
			sum += f.Holds[part]
		}
		above[f.Table] = above[f.Table] || sum > 100
	}
	tables := testkit.Book().Rack()["inside.table"].Most
	for i := range tables + 1 {
		p := page(t, at(application.Chocolate, "inside"), to("inside.table", i))
		table, _, _ := strings.Cut(p.Words[2], ", ")
		if strings.Contains(p.Says(), over) != above[table] {
			t.Errorf("%s: %v", table, above[table])
		}
	}
}

// FR-046: every drink from Drinks and from its country, old or new, hot or cold.
func TestTheDrinks(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Drinks, "")), "From before the bar", "Since", strconv.Itoa(len(ids("drink"))-16)+" drinks")
	listed := map[leaves.Link]int{}
	for _, view := range []string{"old", "new", "hot", "cold", "by-country"} {
		for _, p := range every(t, at(application.Drinks, view)) {
			for _, a := range p.Acts {
				if a.Link.View == "drink" {
					listed[a.Link]++
				}
			}
		}
	}
	for _, id := range ids("drink") {
		if link := leads("drink/" + id); listed[link] < 2 {
			t.Errorf("%s is in %d lists", id, listed[link])
		}
		see(t, "drink/"+id)
	}
	goes(t, see(t, "drink/champurrado"), "country/MX")
}

// FR-050, FR-051: five sources for form V; second-hand figures say so; working is not melting.
func TestSixForms(t *testing.T) {
	t.Parallel()
	forms := page(t, at(application.Crystals, ""))
	holds(t, forms, "Form I", "Form VI", "quoted by later papers, not read in the originals", "Where each form of cocoa butter melts")
	for _, f := range testkit.Held().Sets.Forms {
		if f.Form == "V" && (f.Range != [2]float64{30, 34.5} || len(f.Marks) < 4) {
			t.Errorf("form V is %+v", f)
		}
	}
	for _, id := range ids("form") {
		see(t, "form/"+id)
	}
	working := page(t, at(application.Crystals, "working"))
	holds(t, working, "melts at, °C", "work")
}

// FR-052: a tempering for each chocolate of one paper, by a drawing that says it is one.
func TestTempering(t *testing.T) {
	t.Parallel()
	last := testkit.Book().Rack()["crystals.chocolate"].Most
	for i := range last + 1 {
		holds(t, page(t, at(application.Crystals, "tempering"), to("crystals.chocolate", i)), "Schematic", "Drawn to explain; no measured curve was found.", "Kumbár and others, 2021", "Time has no scale")
	}
	holds(t, page(t, at(application.Crystals, "others")), "Wikipedia", "Wikibooks", "no average is taken")
}

// FR-053, FR-054: the two blooms apart with their photographs; one sample of fat at a time.
func TestBloomAndFat(t *testing.T) {
	t.Parallel()
	bloom := page(t, at(application.Crystals, "bloom"))
	holds(t, bloom, "Bloom of fat", "Bloom of sugar", "a sound piece on the right")
	holds(t, page(t, at(application.Crystals, "microscope")), "50 micrometres long")
	last := testkit.Book().Rack()["crystals.fat"].Most
	for i := range last + 1 {
		holds(t, page(t, at(application.Crystals, "fat"), to("crystals.fat", i)), "Another sample may differ")
	}
	if !slices.Contains(ids("fault"), "f-overtempered") {
		t.Error("no page on what is over-tempered")
	}
}
