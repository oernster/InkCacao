package application_test

import (
	"regexp"
	"slices"
	"strconv"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkcacao/internal/application"
	"inkcacao/testkit"
)

// FR-030, FR-034: the plant with its groups, each with its number.
func TestThePlant(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Plant, "")), "Parts of the plant, "+strconv.Itoa(len(ids("part"))), strconv.Itoa(len(ids("oldname"))-1)+" names, "+strconv.Itoa(len(ids("variety")))+" varieties", strconv.Itoa(len(ids("species")))+" accepted species", strconv.Itoa(len(ids("pest")))+" of them", "Ten clusters")
	holds(t, page(t, at(application.Plant, "relatives")), "Kew accepts 41 species")
	holds(t, page(t, at(application.Plant, "wild")), "native")
	holds(t, see(t, "species/grandiflorum"), "Cupuaçu", "native", "A country is filled as a whole")
	holds(t, page(t, at(application.Plant, "flower")), "midge", "6,000 flowers")
	for _, sort := range []string{"part", "cluster", "oldname", "variety", "species", "genus", "pest"} {
		for _, id := range ids(sort) {
			see(t, sort+"/"+id)
		}
	}
	for _, view := range []string{"parts", "varieties", "every", "pests", "by-kind", "attacked"} {
		for _, p := range every(t, at(application.Plant, view)) {
			if len(p.Acts) == 0 {
				t.Errorf("%s leads nowhere", view)
			}
		}
	}
}

// FR-031: each of the five parts of the pod cut through is reached.
func TestThePodCutThrough(t *testing.T) {
	t.Parallel()
	pod := page(t, at(application.Plant, "pod"))
	holds(t, pod, "Schematic", "Husk", "Pulp", "Bean", "Shell", "Nib")
	goes(t, pod, "part/pod", "part/pulp", "part/seeds", "step/s-winnow", "product/nibs")
}

// FR-032, FR-033: only Criollo is a cluster and an old name; no page calls the others clusters. The age of the taming has both numbers.
func TestClustersAndOldNames(t *testing.T) {
	t.Parallel()
	both := []string{}
	for _, name := range ids("oldname") {
		if slices.Contains(ids("cluster"), name) {
			both = append(both, name)
		}
	}
	if len(ids("cluster")) != 10 || !slices.Equal(both, []string{"criollo"}) {
		t.Errorf("%v are on both of them", both)
	}
	holds(t, page(t, at(application.Plant, "names")), "yes, by the same name", "Forastero", "Trinitario", "Motamayor and others, 2008")
	holds(t, page(t, at(application.Plant, "origin")), "about 3,600 years ago", "2,481 to 13,806 years", "about 3300 BC")
}

// FR-035, FR-036: the steps in their order, each leading on to what it is done with.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	steps := ids("step")
	if len(steps) != 13 || slices.Index(steps, "s-ferment") > slices.Index(steps, "s-dry") {
		t.Errorf("the steps are %v", steps)
	}
	holds(t, page(t, at(application.Pod, "")), "On the farm", "In the factory", "1. Opening the pod", "13. Moulding")
	goes(t, see(t, "step/s-ferment"), "page/heap")
	goes(t, see(t, "step/s-press"), "machine/press")
	for _, id := range steps {
		see(t, "step/"+id)
	}
}

// FR-037, FR-038: the days in the heap as the paper prints them, with a line that measured nothing.
func TestDaysInTheHeap(t *testing.T) {
	t.Parallel()
	for i, run := range testkit.Held().Sets.Runs {
		holds(t, page(t, at(application.Pod, "heap"), leaves.Preset{Dial: "pod.run", To: i}), run.Name, "nothing was measured between them", "No one schedule suits all cacao")
	}
	holds(t, page(t, at(application.Pod, "heap")), "28.1", "32.3", "36.5", "43.4", "45.6", "44.6", "6.43", "4.78")
	for _, view := range []string{"dryers", "roasts"} {
		holds(t, page(t, at(application.Pod, view)), "No one schedule suits all cacao")
	}
	page(t, at(application.Pod, "runs"))
}

// FR-039, FR-040: every machine drawn has a name for each of its numbers at each of its stages.
func TestTheMachines(t *testing.T) {
	t.Parallel()
	of := regexp.MustCompile(`Stage (\d+) of (\d+)`)
	drawn := 0
	for _, id := range ids("machine") {
		first := see(t, "machine/"+id)
		for back, has := first.Ways["Stage back"]; has; back, has = first.Ways["Stage back"] {
			first = page(t, back.Link)
		}
		m := of.FindStringSubmatch(first.Says())
		if m == nil {
			continue
		}
		drawn++
		stages, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatal(err)
		}
		on := first
		for n := 1; n < stages; n++ {
			next, has := on.Ways["Stage on"]
			if !has {
				t.Fatalf("%s: no way on from stage %d", id, n)
			}
			on = page(t, next.Link)
			holds(t, on, "Schematic", "not to scale", "no one maker's machine", "Stage back", "Stage "+strconv.Itoa(n+1))
		}
	}
	if drawn != 11 {
		t.Errorf("%d machines are drawn", drawn)
	}
	holds(t, page(t, at(application.Pod, "machines")), "Cut open, stage by stage", "Other machines", "Tools")
}
