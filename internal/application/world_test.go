package application_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/harvests"

	"inkcacao/internal/application"
	"inkcacao/internal/domain/lands"
	"inkcacao/testkit"
)

// year puts the map and the list at one.
func year(of int) leaves.Preset { return leaves.Preset{Dial: "world.year", To: of} }

// FR-022, FR-023, FR-027: the harvests of a year on the map with their key and FAO's own sum.
func TestTheMapOfHarvests(t *testing.T) {
	t.Parallel()
	last := page(t, at(application.World, ""))
	holds(t, last, "2024", "5,233,245 t", "First: Côte d'Ivoire", "Second: Indonesia", "1,000,000 t and more", "300,000 to 1,000,000 t", "100,000 to 300,000 t", "10,000 to 100,000 t", "less than 10,000 t", "no harvest or not known", "not where chocolate is made")
	holds(t, page(t, at(application.World, ""), year(1976)), "1976", "First: Ghana")
	holds(t, page(t, at(application.World, ""), year(1977)), "First: Côte d'Ivoire", "Second: Ghana")
	holds(t, see(t, "page/harvests"), "Ghana led in every year from 1961 to 1976", "326,700 t", "303,621 t")
	holds(t, page(t, at(application.World, "whole")), "1961", "2024")
}

// FR-024: the countries of a year; 37 of the 57 figures of 2024 are not official and say so.
func TestTheCountriesAsAList(t *testing.T) {
	t.Parallel()
	list := testkit.Held().Lands
	flagged := 0
	for _, row := range list.Grown(list.Last, lands.ByHarvest) {
		if row.Harvest.Flag != harvests.Official {
			flagged++
		}
	}
	if grown := len(list.Grown(list.Last, lands.ByHarvest)); grown != 57 || flagged != 37 {
		t.Errorf("%d of %d are not official", flagged, grown)
	}
	for by, first := range []string{"Côte d'Ivoire", "Côte d'Ivoire", "Côte d'Ivoire", "Angola"} {
		p := page(t, at(application.World, "list"), leaves.Preset{Dial: "world.sort", To: by})
		holds(t, p, "from another body", "official", "20 of the 57")
		if by != 2 && !strings.Contains(p.Says(), first) {
			t.Errorf("sorted by %d it does not begin with %s", by, first)
		}
	}
	holds(t, page(t, at(application.World, "list"), year(1961)), "1961")
	holds(t, page(t, at(application.World, "years")), "1961", "2024")
}

// FR-005, FR-025, FR-026: a country's map with its places by number, its harvests and what is told of it.
func TestOneCountry(t *testing.T) {
	t.Parallel()
	for closer := -1; closer <= 2; closer++ {
		ghana := page(t, leads("country/GH"), leaves.Preset{Dial: "world.closer", To: closer})
		holds(t, ghana, "Ahafo Region", "530,000 t, from another body", "The map shows where cacao grows, not where chocolate is made.")
		goes(t, ghana, "place/ahafo-region", "moment/tetteh-quarshie-plants-cocoa")
	}
	holds(t, see(t, "country/NI"), "not known")
	lacks(t, see(t, "country/NI"), "| 0 t")
	holds(t, page(t, leaves.At(application.World, "figures", "GH")), "Tonnes", "2024")
	holds(t, page(t, leaves.At(application.World, "told", "GH")), "Ghana")
	small := see(t, "country/TO")
	if _, has := small.Ways["Wider"]; has {
		t.Error("the map of a small land steps back into the sea")
	}
	for _, id := range ids("country") {
		see(t, "country/"+id)
	}
}

// FR-025: on the page of a country no sentence tells of one of its places without naming it.
func TestACountryIsNotTakenForItsPlaces(t *testing.T) {
	t.Parallel()
	leans := regexp.MustCompile(`^(It|Its|This|These|There|Some|The (region|area|town|city|state|district|province|main|valley|soils|major|largest|most))\b`)
	for _, id := range ids("country") {
		for _, words := range see(t, "country/"+id).Words {
			for _, one := range testkit.Held().Almanac.Things {
				if one.Sort != "place" || one.Group != id || !leans.MatchString(words) || !slices.Contains(one.Says(), words) {
					continue
				}
				if !slices.ContainsFunc(strings.Fields(one.Name), func(w string) bool { return len(w) > 4 && w != "Region" && strings.Contains(words, w) }) {
					t.Errorf("%s: %q does not name %s", id, words, one.Name)
				}
			}
		}
	}
}

// FR-073: labour told plainly on the page of its country and in the timeline.
func TestLabourInItsCountry(t *testing.T) {
	t.Parallel()
	goes(t, see(t, "country/ST"), "moment/the-chocolate-islands")
	holds(t, see(t, "country/ST"), "Slavery", "Forced labour")
	holds(t, see(t, "country/CI"), "Child labour")
	labour := page(t, at(application.History, "labour"))
	holds(t, labour, "slavery", "forced labour", "child labour", "land")
}

// The growing places and the protected names, each with its page.
func TestPlacesAndNames(t *testing.T) {
	t.Parallel()
	if n := len(ids("place")); n != 71 {
		t.Errorf("%d places", n)
	}
	for _, id := range ids("place") {
		see(t, "place/"+id)
	}
	for _, id := range ids("protected") {
		holds(t, see(t, "protected/"+id), "protected")
	}
	rows := 0
	for _, p := range every(t, at(application.World, "places")) {
		for _, a := range p.Acts {
			if a.Link.View == "place" {
				rows++
			}
		}
	}
	if rows < len(ids("place")) {
		t.Errorf("%d places are listed", rows)
	}
	goes(t, page(t, at(application.World, "protected-names")), "protected/"+ids("protected")[0])
}

// A country without places, words or harvests still has its page (FR-005, FR-020).
func TestALandWithLittle(t *testing.T) {
	t.Parallel()
	ghana := leads("country/GH")
	for _, c := range []struct {
		change      func(*application.Held)
		at          leaves.Link
		want, never string
	}{
		{func(h *application.Held) { h.Dots = nil }, ghana, "530,000 t", "Ahafo"},
		{func(h *application.Held) { h.Dots = slices.Concat(h.Dots, h.Dots) }, ghana, "Places lists the other 2.", "never"},
		{func(h *application.Held) {
			h.Lands = lands.New(append(h.Lands.All(), h.Lands.World(), &lands.Land{Code: "QQ", Name: "An island"}))
		}, leaves.At(application.World, "country", "QQ"), "An island", "tonnes"},
		{func(h *application.Held) {
			h.Lands = lands.New(append(h.Lands.All(), h.Lands.World(), &lands.Land{Code: "QQ", Name: "An island", Harvest: &harvests.Series{Years: []int{1970}, Values: []float64{1e9}, Flags: "A"}}))
		}, leads("page/harvests"), "The two changed places.", "led in every year"},
		{func(h *application.Held) { h.Ranges = nil }, leads("species/grandiflorum"), "Cupuaçu", "brought there"},
		{func(h *application.Held) { h.Laws = nil }, at(application.Chocolate, "word"), "What may be called milk chocolate?", "at least 25%"},
		{func(h *application.Held) { // caffeine with the atoms of theobromine has no methyl group to ring
			for i := range h.Molecules {
				if h.Molecules[i].ID == "caffeine" {
					h.Molecules[i].Atoms, h.Molecules[i].Bonds = h.Molecules[0].Atoms, h.Molecules[0].Bonds
				}
			}
		}, at(application.Theobromine, ""), "Caffeine", "never"},
		{func(h *application.Held) { h.Tables = nil }, at(application.Pod, "dryers"), "false", "true"},
		{func(h *application.Held) { h.Sets.Aroma[0].Beans[0].Times = 0 }, at(application.Science, "beans"), "not given", "never"},
	} {
		if said := drawnWith(c.change, c.at); !strings.Contains(said, c.want) || strings.Contains(said, c.never) {
			t.Errorf("%q or %q in %.500s", c.want, c.never, said)
		}
	}
}
