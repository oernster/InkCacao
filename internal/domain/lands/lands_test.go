package lands

import (
	"testing"

	"remarkablepro-common/domain/harvests"
)

func series(first int, flags string, values ...float64) *harvests.Series {
	s := &harvests.Series{Values: values, Flags: flags}
	for i := range values {
		s.Years = append(s.Years, first+i)
	}
	return s
}

func some() *List {
	return New([]*Land{
		{Code: World, Name: "World", Harvest: series(1961, "AA", 30, 40)},
		{Code: "BB", Name: "First", Harvest: series(1961, "AE", 10, 5), Area: series(1961, "AA", 1, 9)},
		{Code: "CC", Name: "Second", Harvest: series(1961, "AA", 20, 30), Yield: series(1961, "AA", 7, 7)},
		{Code: "DD", Name: "Third", Harvest: series(1961, "AA", 0, 1), Area: series(1961, "AA", 1, 3)},
		{Code: "EE", Name: "Fourth"},
	})
}

func names(of []Row) (out string) {
	for _, r := range of {
		out += r.Land.Code + " "
	}
	return out
}

// The countries of a year stand as they are asked for; one of no harvest is left out and what is not known
// stands last (FR-024).
func TestTheCountriesOfAYear(t *testing.T) {
	t.Parallel()
	l := some()
	if l.First != 1961 || l.Last != 1962 || len(l.All()) != 4 || l.World().Name != "World" || l.One("CC").Name != "Second" || l.One("ZZ") != nil {
		t.Fatalf("the list is %+v", l)
	}
	for _, c := range []struct {
		year int
		by   By
		want string
	}{{1961, ByHarvest, "CC BB "}, {1962, ByHarvest, "CC BB DD "}, {1962, ByArea, "BB DD CC "}, {1962, ByYield, "CC BB DD "}, {1962, ByName, "BB CC DD "}, {1950, ByHarvest, ""}} {
		if got := names(l.Grown(c.year, c.by)); got != c.want {
			t.Errorf("%d by %d: %q, not %q", c.year, c.by, got, c.want)
		}
	}
}

// A list without the row of the world has no years.
func TestNoWorld(t *testing.T) {
	t.Parallel()
	if l := New([]*Land{{Code: World}}); l.First != 0 || l.Last != 0 {
		t.Errorf("years %d to %d", l.First, l.Last)
	}
}

// Each harvest stands in one of five steps (FR-022).
func TestTheStepOfAHarvest(t *testing.T) {
	t.Parallel()
	for tonnes, want := range map[float64]int{2e6: 0, 1e6: 0, 999_999: 1, 1e5: 2, 10_000: 3, 9_999: 4, 0: 4} {
		if got := Step(tonnes); got != want {
			t.Errorf("%v t is of step %d, not %d", tonnes, got, want)
		}
	}
}
