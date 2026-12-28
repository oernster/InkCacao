// Package measured is what others measured of cacao and chocolate, as they printed it; also what laws ask of them
// (REQUIREMENTS.md FR-037, FR-044, FR-050 to FR-062).
package measured

import (
	"slices"

	"inkcacao/internal/domain/flow"
)

// Point is a value at a day, with how far its samples spread and how the paper prints it.
type Point struct {
	At, Value, Spread float64
	Printed           string
}

// Run is one heap of beans: how long its pods were kept, whether pulp was taken off before, the warmth of the heap
// in °C and the acidity of the bean by the day. Of says what the acidity is of.
type Run struct {
	ID, Study, Name, Depulped, Of string
	Days                          float64
	Stored                        float64
	Warmth, Acid                  []Point
}

// Temper is the temperatures of one chocolate by one source, each from the least to the most, in °C.
type Temper struct {
	Name, Source     string
	Melt, Cool, Work [2]float64
}

// Sourced is a melting point as one source gives it; Form is a crystal of cocoa butter, melting within Range.
type Sourced struct {
	Source  string
	Celsius float64
}

type Form struct {
	Form  string
	Range [2]float64
	Marks []Sourced
}

// Part is a share of a fat as printed.
type Part struct {
	Name, Printed string
	Percent       float64
}

// Fat is one sample of cocoa butter: its acids and the fats they make up.
type Fat struct {
	ID, Name, Study, Unit string
	Acids, Triglycerides  []Part
}

// Smelt is how much of a compound a bean holds, in micrograms for each kilogram, with how many times that is what a
// nose can just tell; 0 where the paper gives no threshold.
type Smelt struct {
	Bean          string
	Amount, Times float64
}

// Compound is one that a bean smells of.
type Compound struct {
	Compound, Odour, Group, Threshold string
	Beans                             []Smelt
}

// In is what a bean holds of it; false where it was not found there.
func (c Compound) In(bean string) (Smelt, bool) {
	if i := slices.IndexFunc(c.Beans, func(s Smelt) bool { return s.Bean == bean }); i >= 0 {
		return c.Beans[i], true
	}
	return Smelt{}, false
}

// Spread is a mean between the least and the most.
type Spread struct{ Mean, Low, High float64 }

// Bars are those of one study in one group of cocoa percentages, in grams for each kilogram.
type Bars struct {
	Name                  string
	Theobromine, Caffeine Spread
}

// Sets are the measurements.
type Sets struct {
	Runs   []Run
	Flow   []flow.Fit
	Temper []Temper
	Forms  []Form
	Fats   []Fat
	Aroma  []Compound
	Bars   []Bars
}

// Run is a heap by its ID; nil for none.
func (s *Sets) Run(id string) *Run {
	if i := slices.IndexFunc(s.Runs, func(r Run) bool { return r.ID == id }); i >= 0 {
		return &s.Runs[i]
	}
	return nil
}

// Flowing are the five chocolates of the paper at a warmth, sheared faster and faster.
func (s *Sets) Flowing(celsius int) (out []flow.Fit) {
	for _, f := range s.Flow {
		if f.Celsius == celsius && f.Rising {
			out = append(out, f)
		}
	}
	return out
}

// Of are the temperatures that one source gives.
func (s *Sets) Of(source string) (out []Temper) {
	for _, t := range s.Temper {
		if t.Source == source {
			out = append(out, t)
		}
	}
	return out
}

// Value is one of a food, in milligrams in 100 g: how the table came by it, on how many samples it rests and the least
// and the most of them, where the table says.
type Value struct {
	Value       float64
	How         string
	Samples     int
	Least, Most *float64
}

const hundred = 100

// Within is what a piece of so many grams holds, in milligrams.
func Within(perHundred, grams float64) float64 { return perHundred * grams / hundred }

// Food is one of a food table with its theobromine and its caffeine; nil for what the table does not give.
type Food struct {
	ID, Table, Food       string
	Theobromine, Caffeine *Value
}

// Share is what a law asks for of a part: at least, at most or less than so much in a hundred.
type Share struct {
	Of, Bound string
	Percent   float64
}

// Law is what a word may be used for in one place.
type Law struct {
	ID, Where, Word string
	Shares          []Share
}

// Table is figures of a study as rows.
type Table struct {
	ID, Study, Name string
	Heads           []string
	Rows            [][]string
	Says            []string
}
