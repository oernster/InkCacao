package mixed

import (
	"math"
	"testing"
)

const near = 1e-9

func same(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*math.Max(1, math.Abs(want)) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-084 and the reference cases of the research, each worked out in two ways apart from the app (NFR-ACCURATE-002).
func TestCocoaPercentage(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of   Bar
		want float64
	}{{Bar{Mass: 600, Butter: 100, Sugar: 300}, 70}, {Bar{Mass: 50, Butter: 10, Sugar: 39.2, Milk: .8}, 60}, {Bar{Mass: 120, Butter: 210, Milk: 200, Sugar: 470}, 33}, {Bar{Powder: 10, Sugar: 30}, 25}} {
		got, known := c.of.Cocoa()
		if !known {
			t.Errorf("%v gives nothing", c.of)
		}
		same(t, "cocoa", got, c.want)
	}
	if _, known := (Bar{}).Cocoa(); known {
		t.Error("nothing has a percentage")
	}
	same(t, "sugar", Bar{Mass: 600, Butter: 100, Sugar: 300}.Share(300), 30)
	same(t, "nothing", Bar{}.Share(300), 0)
}

// FR-085: by what it weighs, by the chocolate or by the cream.
func TestGanache(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ parts, all, chocolate, cream float64 }{{2, 450, 300, 150}, {1, 500, 250, 250}, {1.5, 1000, 600, 400}, {1 / 1.5, 300, 120, 180}} {
		for _, g := range []Ganache{Whole(c.parts, c.all), WithChocolate(c.parts, c.chocolate), WithCream(c.parts, c.cream)} {
			same(t, "chocolate", g.Chocolate, c.chocolate)
			same(t, "cream", g.Cream, c.cream)
			same(t, "all", g.All(), c.all)
		}
	}
}
