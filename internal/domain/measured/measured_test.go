package measured

import (
	"testing"

	"inkcacao/internal/domain/flow"
)

var sets = Sets{
	Runs:   []Run{{ID: "a"}, {ID: "b"}},
	Flow:   []flow.Fit{{Chocolate: "Dark", Celsius: 40, Rising: true}, {Chocolate: "Dark", Celsius: 40}, {Chocolate: "Dark", Celsius: 36, Rising: true}, {Chocolate: "Milk", Celsius: 40, Rising: true}},
	Temper: []Temper{{Name: "Dark", Source: "one"}, {Name: "Dark", Source: "another"}},
}

func TestWhatIsAskedOfTheSets(t *testing.T) {
	t.Parallel()
	if sets.Run("b") != &sets.Runs[1] || sets.Run("c") != nil {
		t.Error("a run is not found by its ID")
	}
	if got := sets.Flowing(40); len(got) != 2 || got[1].Chocolate != "Milk" {
		t.Errorf("at 40 °C there flow %v", got)
	}
	if got := sets.Of("another"); len(got) != 1 {
		t.Errorf("another source gives %v", got)
	}
}

// FR-059: a compound that was not found in a bean is not a nought.
func TestACompoundInABean(t *testing.T) {
	t.Parallel()
	c := Compound{Beans: []Smelt{{Bean: "Catongo", Amount: 3}}}
	if got, has := c.In("Catongo"); !has || got.Amount != 3 {
		t.Errorf("Catongo holds %v", got)
	}
	if _, has := c.In("P7"); has {
		t.Error("P7 holds it")
	}
}

// FR-086, by cases worked out apart from the app (NFR-ACCURATE-002).
func TestWithinAPiece(t *testing.T) {
	t.Parallel()
	for _, c := range [][3]float64{{493, 30, 147.9}, {450, 30, 135}, {560, 30, 168}, {802, 25, 200.5}} {
		if got := Within(c[0], c[1]); got-c[2] > 1e-9 || c[2]-got > 1e-9 {
			t.Errorf("%v mg in 100 g is %v mg in %v g", c[0], got, c[1])
		}
	}
}
