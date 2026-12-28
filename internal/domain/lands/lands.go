// Package lands is the countries that harvest cacao by year and the lands in which the species of its genus
// grow wild (REQUIREMENTS.md FR-022 to FR-027 and FR-034).
package lands

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/harvests"
	"remarkablepro-common/domain/told"
)

// World is the code of FAO's own row for all of it.
const World = "World"

// Land is one country by its two letters. Harvest is in tonnes, Area in hectares and Yield in kilograms from one
// hectare; one that FAO gives nothing for is nil. See is what is told of it.
type Land struct {
	Code, Name           string
	Harvest, Area, Yield *harvests.Series
	See                  []told.Ref
}

// By is what the countries are sorted by.
type By int

// The ways to sort them.
const (
	ByHarvest By = iota
	ByArea
	ByYield
	ByName
)

// Figure is one that may not be known.
type Figure struct {
	harvests.Figure
	Known bool
}

func in(s *harvests.Series, year int) Figure {
	if s == nil {
		return Figure{}
	}
	f, known := s.In(year)
	return Figure{f, known}
}

// Row is what a country harvested in a year.
type Row struct {
	Land                 *Land
	Harvest, Area, Yield Figure
}

// In is a country's row of a year.
func (l *Land) In(year int) Row {
	return Row{Land: l, Harvest: in(l.Harvest, year), Area: in(l.Area, year), Yield: in(l.Yield, year)}
}

// List is all of them. First and Last are the years the harvests go from and to.
type List struct {
	all         []*Land
	by          map[string]*Land
	world       *Land
	First, Last int
}

// New is the list of some countries; FAO's row of the whole world is among them.
func New(all []*Land) *List {
	l := &List{by: map[string]*Land{}}
	for _, of := range all {
		if of.Code != World {
			l.all = append(l.all, of)
			l.by[of.Code] = of
			continue
		}
		l.world = of
		if s := of.Harvest; s != nil && len(s.Years) > 0 {
			l.First, l.Last = s.Years[0], s.Years[len(s.Years)-1]
		}
	}
	return l
}

// All are the countries by their names.
func (l *List) All() []*Land { return l.all }

// World is FAO's own row for all of them; nil where it is not held.
func (l *List) World() *Land { return l.world }

// One is a country by its code; nil where there is none.
func (l *List) One(code string) *Land { return l.by[code] }

// Grown are the countries that harvested in a year, the greatest first or as they are asked for by; what is not
// known stands last.
func (l *List) Grown(year int, by By) (out []Row) {
	for _, of := range l.all {
		if r := of.In(year); r.Harvest.Known && r.Harvest.Value > 0 {
			out = append(out, r)
		}
	}
	sorted := map[By]func(Row) Figure{
		ByHarvest: func(r Row) Figure { return r.Harvest }, ByArea: func(r Row) Figure { return r.Area }, ByYield: func(r Row) Figure { return r.Yield },
	}[by]
	if sorted == nil {
		return out
	}
	slices.SortStableFunc(out, func(a, b Row) int {
		x, y := sorted(a), sorted(b)
		if x.Known != y.Known {
			return cmp.Compare(rank(x.Known), rank(y.Known))
		}
		return cmp.Compare(y.Value, x.Value)
	})
	return out
}

func rank(known bool) int {
	if known {
		return 0
	}
	return 1
}

// Steps are the least harvest of each of the map's five steps, in tonnes, the greatest first.
var Steps = []float64{1e6, 3e5, 1e5, 1e4, 0}

// Step is that of a harvest, from 0 for the greatest.
func Step(tonnes float64) int {
	return slices.IndexFunc(Steps, func(least float64) bool { return tonnes >= least })
}

// Dot is a place where cacao grows, by the ID of what is told of it.
type Dot struct {
	ID, Code string
	Lon, Lat float64
}

// Area is a part of the world as Kew names it, with whether people brought the species there.
type Area struct {
	Name       string
	Introduced bool
}

// Range is where a species grows: the codes of the countries it is native to and of those it was brought to.
type Range struct {
	ID                 string
	Native, Introduced []string
	Areas              []Area
}
