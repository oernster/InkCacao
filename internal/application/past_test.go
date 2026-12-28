package application_test

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

// FR-065: four doors, each with the number of what is behind it.
func TestTheWorkshop(t *testing.T) {
	t.Parallel()
	doors := page(t, at(application.Workshop, ""))
	recipes := testkit.Held().Almanac.Recipes.All()
	holds(t, doors, "Techniques | "+strconv.Itoa(len(ids("technique"))), "Tools | "+strconv.Itoa(len(ids("tool"))), "Recipes | "+strconv.Itoa(len(recipes)), "When it goes wrong | "+strconv.Itoa(len(ids("fault"))))
	for _, sort := range []string{"tool", "technique", "fault"} {
		for _, id := range ids(sort) {
			see(t, sort+"/"+id)
		}
	}
	for _, view := range []string{"tools", "techniques", "faults"} {
		page(t, at(application.Workshop, view))
	}
}

// FR-066: every recipe is once in the lists.
func TestTheRecipes(t *testing.T) {
	t.Parallel()
	listed := map[leaves.Link]int{}
	groups := map[leaves.Link]bool{}
	for _, a := range page(t, at(application.Workshop, "recipes")).Acts {
		if a.Link.View == "recipes-of" {
			groups[a.Link] = true
		}
	}
	for group := range groups {
		seen := map[leaves.Link]bool{}
		for _, p := range every(t, group) {
			for _, a := range p.Acts {
				if a.Link.View == "recipe" {
					seen[a.Link] = true
				}
			}
		}
		for link := range seen {
			listed[link]++
		}
	}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		if n := listed[leads("recipe/"+r.ID)]; n != 1 {
			t.Errorf("%s is in %d lists", r.ID, n)
		}
	}
	holds(t, see(t, "recipe/farmer-caramels"), "Shown as history, not as guidance for today's kitchen.")
}

// FR-067: a recipe in cups shows cups and is made again by batches, never by mass.
func TestOneRecipe(t *testing.T) {
	t.Parallel()
	of := see(t, "recipe/buckeyes")
	holds(t, of, "3 cups (375 g/13.2 oz) powdered sugar")
	more, has := of.Ways["Make more or less"]
	if !has || more.Link.View != "times" {
		t.Errorf("it is made again by %+v", more)
	}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		see(t, "recipe/"+r.ID)
	}
	page(t, leaves.At(application.Workshop, "of", "sweet/truffle"))
}

// warned are the words of a recipe that call for a warning (FR-068, FR-070).
var warned = map[string]*regexp.Regexp{
	"burns": regexp.MustCompile(`(?i)(soft|firm|hard)[- ]ball|2[2-9]\d ?°? ?F|1[12]\d ?°C|boil (water and )?(sugar|syrup|molasses)|sugar, and (water. Let|stir until it begins to) boil`),
}

// cream is fresh cream among the foods of a recipe; hot drinks and sweets boiled with it are not kept in a fridge.
var (
	cream  = regexp.MustCompile(`(?i)(\d|cups?|pints?|quarts?|tablespoons|double|fresh|of) cream\b`)
	spoils = []string{"Sauces", "Desserts", "Sweets, today"}
)

// FR-068, FR-070: the words of an authority beside every recipe that boils sugar, holds raw egg or keeps fresh cream.
func TestTheWarnings(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]string{"burns": "under cool running water for 20 minutes", "chill": "Your fridge should be set between 0 and 5°C", "eggs": "treated to destroy Salmonella"} {
		shown := 0
		for _, r := range testkit.Held().Almanac.Recipes.All() {
			if slices.Contains(r.Warns, id) {
				holds(t, see(t, "recipe/"+r.ID), want)
				shown++
			}
		}
		if shown == 0 {
			t.Errorf("no recipe warns of %s", id)
		}
	}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		words := strings.Join(slices.Concat(r.Steps, r.Printed), " ")
		for id, calls := range warned {
			if found := calls.FindString(words); found != "" && !slices.Contains(r.Warns, id) {
				t.Errorf("%s says %q and has no warning of %s", r.ID, found, id)
			}
		}
		if r.Old && r.Year == 0 {
			t.Errorf("%s is of an old book of no year", r.ID)
		}
		if found := cream.FindString(strings.Join(r.Amounts, "; ") + " " + words); found != "" && slices.Contains(spoils, r.Group) && !slices.Contains(r.Warns, "chill") {
			t.Errorf("%s has %q and no words on keeping it cold", r.ID, found)
		}
	}
}

// FR-069: a fault may have a cause; a dull bar leads to Crystals.
func TestWhenItGoesWrong(t *testing.T) {
	t.Parallel()
	for _, id := range ids("fault") {
		holds(t, see(t, "fault/"+id), "may be")
	}
	goes(t, see(t, "fault/f-untempered"), "page/crystals")
}

// FR-071, FR-072: the moments through time, each with its place and its kind; the contested ones say so.
func TestThroughTime(t *testing.T) {
	t.Parallel()
	first := page(t, at(application.History, ""))
	holds(t, first, "about 3300 BC", "Cacao at Santa Ana in Ecuador", "One step is", "a number stands for that many")
	all := testkit.Held().Almanac.Moments.All()
	contested := 0
	for _, m := range all {
		p := see(t, almanac.MomentSort+"/"+m.ID)
		holds(t, p, m.Date, m.Place, m.Kind)
		if m.Contested != "" {
			contested++
			holds(t, p, "Contested")
		}
	}
	if len(all) != 119 || contested != 27 {
		t.Errorf("%d of %d are contested", contested, len(all))
	}
	goes(t, see(t, "moment/lindts-conche"), "person/lindt", "machine/conche")
	holds(t, page(t, at(application.History, "first")), "The cocoa press", "One source gives the patent to the father, Casparus")
}

// FR-073: slavery, forced labour, child labour and land can each be chosen.
func TestLabourCanBeChosen(t *testing.T) {
	t.Parallel()
	kinds := page(t, at(application.History, "kinds"))
	labour := page(t, at(application.History, "labour"))
	for _, k := range []string{"Slavery", "Forced labour", "Child labour", "Land"} {
		holds(t, kinds, k)
		if _, has := labour.Ways[k]; !has {
			t.Errorf("%s cannot be chosen", k)
		}
	}
}

// FR-074, FR-075: the people in the order they lived; eight patents show a drawing. The customs, each with its page.
func TestPeoplePatentsAndCustoms(t *testing.T) {
	t.Parallel()
	if people := testkit.Held().Almanac.People.All(); len(people) != 29 {
		t.Errorf("%d people", len(people))
	}
	last := 0
	for _, p := range testkit.Held().Almanac.People.All() {
		if p.Year == 0 { // the year is not known
			continue
		}
		if p.Year < last {
			t.Errorf("%s of %d stands after somebody of %d", p.Name, p.Year, last)
		}
		last = p.Year
	}
	for _, p := range testkit.Held().Almanac.People.All() {
		see(t, almanac.PersonSort+"/"+p.ID)
	}
	drawings := 0
	for _, p := range testkit.Held().Almanac.Patents.All() {
		holds(t, page(t, leaves.At(application.History, "patent", p.ID)), p.Filed, p.Granted)
		if p.Drawing != "" {
			drawings++
		}
	}
	if drawings < 8 {
		t.Errorf("%d patents show a drawing", drawings)
	}
	for _, id := range ids("custom") {
		see(t, "custom/"+id)
	}
	if len(every(t, at(application.History, "customs"))) == 0 {
		t.Error("no customs are listed")
	}
}
