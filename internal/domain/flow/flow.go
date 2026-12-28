// Package flow is the three equations that a paper lays over the push it takes to shear chocolate at a speed
// (REQUIREMENTS.md FR-058).
package flow

import "math"

// The speeds between which the paper measured, for each second. Nothing is known outside them.
const (
	Least = 1.0
	Most  = 500.0
)

// Law is an equation of flow by its number.
type Law int

// The equations.
const (
	Casson Law = iota
	Bingham
	Herschel
)

// Names are what the equations are called.
var Names = []string{"Casson", "Bingham", "Herschel-Bulkley"}

// Fit is what the paper found for a chocolate at a warmth: for Casson and Bingham the yield stress in pascal with
// the viscosity in pascal seconds, for Herschel and Bulkley the yield stress, the consistency and the power.
type Fit struct {
	Chocolate       string
	Celsius         int
	Rising          bool
	Bingham, Casson [2]float64
	Herschel        [3]float64
}

// Yield is the push below which the chocolate stands still by an equation, in pascal.
func (f Fit) Yield(by Law) float64 {
	switch by {
	case Bingham:
		return f.Bingham[0]
	case Herschel:
		return f.Herschel[0]
	}
	return f.Casson[0]
}

// Stress is the push it takes to shear the chocolate so many times a second, in pascal; false outside what was
// measured.
func (f Fit) Stress(by Law, speed float64) (float64, bool) {
	if speed < Least || speed > Most {
		return 0, false
	}
	switch by {
	case Bingham:
		return f.Bingham[0] + f.Bingham[1]*speed, true
	case Herschel:
		return f.Herschel[0] + f.Herschel[1]*math.Pow(speed, f.Herschel[2]), true
	}
	root := math.Sqrt(f.Casson[0]) + math.Sqrt(f.Casson[1]*speed)
	return root * root, true
}
