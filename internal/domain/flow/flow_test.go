package flow

import (
	"math"
	"testing"
)

var dark = Fit{Casson: [2]float64{8.695, 2.5}, Bingham: [2]float64{27.73, 3}, Herschel: [3]float64{20.29, 6, .85}}

// FR-058: each equation has its own yield stress for one chocolate.
func TestEachEquationHasItsOwnYield(t *testing.T) {
	t.Parallel()
	for law, want := range map[Law]float64{Casson: 8.695, Bingham: 27.73, Herschel: 20.29} {
		if got := dark.Yield(law); got != want {
			t.Errorf("%s: %v, not %v", Names[law], got, want)
		}
	}
}

func TestStressAtASpeed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		law         Law
		speed, want float64
	}{{Bingham, 10, 57.73}, {Herschel, 1, 26.29}, {Casson, 1, 8.695 + 2.5 + 2*math.Sqrt(8.695*2.5)}, {Casson, 500, math.Pow(math.Sqrt(8.695)+math.Sqrt(1250), 2)}} {
		if got, known := dark.Stress(c.law, c.speed); !known || math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s at %v: %v, not %v", Names[c.law], c.speed, got, c.want)
		}
	}
}

// Nothing is said of a speed that the paper did not measure.
func TestOutsideWhatWasMeasured(t *testing.T) {
	t.Parallel()
	for _, speed := range []float64{.5, 501} {
		if _, known := dark.Stress(Casson, speed); known {
			t.Errorf("%v a second is known", speed)
		}
	}
}
