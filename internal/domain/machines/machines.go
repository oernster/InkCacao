// Package machines is the machines of a chocolate factory cut open, stage by stage, as they are drawn to explain
// (REQUIREMENTS.md FR-039, FR-040). Each is of no one maker and has no scale. Places are across to the right,
// then down, in the drawing's own units.
package machines

import (
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
)

// Role is what a part is, which tells how it is filled.
type Role int

// The roles. What is white with a line round it is Bare.
const (
	Bare Role = iota
	Steel
	Dark
	Stone
	Bean
	Shell
	Nib
	Mass
	Chocolate
	Butter
	Cake
	Sugar
	Filling
	Cold
	Setting
	Warm
	Flame
	Steam
	Ground
)

// Part is a piece of a stage. Pieces of one Plane lie at one depth: none of them lies over another. Those of
// another plane are before or behind them.
type Part struct {
	Name   string
	Role   Role
	Plane  string
	Shapes []outlines.Shape
}

// Flow is where something goes, with the role of what goes there; Bare for air.
type Flow struct {
	Of Role
	At []outlines.Point
}

// Label names a place from the column at one side of the drawing.
type Label struct {
	Words string
	Right bool
	To    outlines.Point
}

// Stage is one of the positions a machine passes through, with what happens in it.
type Stage struct {
	Name, Says string
	Parts      []Part
	Flows      []Flow
	Labels     []Label
}

// Machine is one with its stages, all in a box so wide and so high. After is what its construction is taken from.
type Machine struct {
	ID, Name, After string
	Wide, High      float64
	Stages          []Stage
}

// Line is how far two parts of a plane may lie over each other: the width of a drawn line in the drawings' units.
const Line = 4.0

// Clash is how deep a part lies within another of its plane, at the worst, with the names of both.
func (s Stage) Clash() (deep float64, a, b string) {
	of := outlines.Stage{Name: s.Name}
	for _, p := range s.Parts {
		of.Parts = append(of.Parts, outlines.Part{Name: p.Name, Body: p.Name, Plane: p.Plane, Shapes: p.Shapes})
	}
	return of.Clash()
}

// Roles are what the parts of a stage are, each once, in the order of the roles.
func (s Stage) Roles() (out []Role) {
	for _, p := range s.Parts {
		out = append(out, p.Role)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// All are the machines, in the order in which chocolate passes them; also the drawing of bloom.
var All = []Machine{roaster(), winnower(), mill(), press(), melanger(), refiner(), conche(), ballMill(), temperer(), enrober(), mould(), bloom()}

// One is a machine by its ID; nil for none.
func One(id string) *Machine {
	if i := slices.IndexFunc(All, func(m Machine) bool { return m.ID == id }); i >= 0 {
		return &All[i]
	}
	return nil
}

type point = outlines.Point

func shape(at ...point) outlines.Shape { return outlines.Shape{Outline: at} }

func box(x, y, w, h float64) outlines.Shape {
	return shape(point{x, y}, point{x + w, y}, point{x + w, y + h}, point{x, y + h})
}

// frame is a box with another cut out of it, a wall so thick all round.
func frame(x, y, w, h, wall float64) outlines.Shape {
	s := box(x, y, w, h)
	s.Holes = [][]point{box(x+wall, y+wall, w-2*wall, h-2*wall).Outline}
	return s
}

// round is part of a disc between two angles in degrees, from the right and downwards.
func round(x, y, r, from, to float64) []point {
	const each = 12.0
	steps := int(math.Ceil((to - from) / each))
	var out []point
	for i := range steps + 1 {
		a := (from + (to-from)*float64(i)/float64(steps)) * math.Pi / 180
		out = append(out, point{x + r*math.Cos(a), y + r*math.Sin(a)})
	}
	return out
}

func disc(x, y, r float64) outlines.Shape { return shape(round(x, y, r, 0, 348)...) }

func ring(x, y, r, wall float64) outlines.Shape {
	s := disc(x, y, r)
	s.Holes = [][]point{round(x, y, r-wall, 0, 348)}
	return s
}

func part(name string, role Role, of ...outlines.Shape) Part {
	return Part{Name: name, Role: role, Shapes: of}
}

// on puts a part before or behind the others.
func (p Part) on(plane string) Part {
	p.Plane = plane
	return p
}

// discs are balls or beans of one size at some places.
func discs(r float64, at ...point) (out []outlines.Shape) {
	for _, p := range at {
		out = append(out, disc(p[0], p[1], r))
	}
	return out
}

func flow(of Role, at ...point) Flow { return Flow{Of: of, At: at} }

func left(words string, x, y float64) Label { return Label{Words: words, To: point{x, y}} }
func right(words string, x, y float64) Label {
	return Label{Words: words, Right: true, To: point{x, y}}
}

func joined(of ...[]Part) (out []Part) {
	for _, p := range of {
		out = append(out, p...)
	}
	return out
}

// with are the labels that every stage has and those of one of them.
func with(all []Label, more ...Label) []Label { return append(slices.Clone(all), more...) }
