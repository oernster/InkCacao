package application

import (
	"fmt"
	"slices"
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	shaped "remarkablepro-common/domain/outlines"

	"inkcacao/internal/domain/machines"
)

// notScale is on every page of a machine that is drawn (FR-040).
const notScale = "The drawing explains. It is not to scale and is of no one maker's machine."

// bloomed is the drawing that is of no machine: the surface of a bar with bloom on it.
const bloomed = "bloom"

// mechanism is a machine cut open; nil for one that is not drawn.
func mechanism(id string) *machines.Machine {
	if id == bloomed {
		return nil
	}
	return machines.One(id)
}

// looks is how each part of a machine is filled and what its key says; one with no words needs none, for it is
// named on the drawing.
var looks = map[machines.Role]struct {
	fill  leaves.Fill
	words string
}{
	machines.Bare: {white, ""}, machines.Steel: {leaves.Fill{Hue: leaves.Grey}, ""}, machines.Dark: {black, ""}, machines.Stone: {leaves.Fill{Hue: leaves.Grey, Pattern: "level"}, ""}, machines.Ground: {white, ""},
	machines.Bean: {leaves.Fill{Hue: leaves.Purple}, "bean"}, machines.Shell: {leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}, "shell"}, machines.Nib: {leaves.Fill{Hue: leaves.Purple, Pattern: "dots"}, "nib"},
	machines.Mass: {massFill, "cocoa mass"}, machines.Chocolate: {chocoFill, "chocolate"}, machines.Butter: {butterFill, "cocoa butter"}, machines.Cake: {leaves.Fill{Hue: leaves.Orange, Pattern: "level"}, "cocoa"},
	machines.Sugar: {sugarFill, "sugar"}, machines.Filling: {leaves.Fill{Hue: leaves.Green, Pattern: "grid"}, "filling"}, machines.Cold: {waterFill, "cooling water"}, machines.Setting: {milkFill, "water, crystals form"},
	machines.Warm: {leaves.Fill{Hue: leaves.Orange, Pattern: "dots"}, "warming water"}, machines.Flame: {leaves.Fill{Hue: leaves.Red}, "flame"}, machines.Steam: {leaves.Fill{Hue: leaves.Red}, "steam"},
}

// keyed is what the hues of a stage stand for.
func keyed(s machines.Stage, across int) (out []leaves.Block) {
	key := leaves.Key{Across: across}
	roles := s.Roles()
	for _, f := range s.Flows {
		roles = append(roles, f.Of)
	}
	slices.Sort(roles)
	for _, r := range slices.Compact(roles) {
		if l := looks[r]; l.words != "" {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: l.fill, Words: l.words})
		}
	}
	return []leaves.Block{key}
}

// joined is the outline of a shape with its holes joined to it, so that one line goes round all of it.
func joined(s shaped.Shape) (out [][2]float64) {
	for _, p := range s.Outline {
		out = append(out, p)
	}
	out = append(out, s.Outline[0])
	for _, h := range s.Holes {
		for i := len(h) - 1; i >= 0; i-- {
			out = append(out, h[i])
		}
		out = append(out, h[len(h)-1], s.Outline[0])
	}
	return out
}

// cut is a stage of a machine with the names of its parts or without them where there is no room for any.
func cut(m *machines.Machine, s machines.Stage, named bool) leaves.Drawing {
	const side, foot, edge, thin, wide, small, from = 235, 24, 4, 2, 12, 5, 34
	return func(r leaves.Room) (out []leaves.Mark) {
		room, line, thick := r.W, float64(thin), float64(small)
		if named {
			room, line, thick = r.W-2*side, edge, wide
		}
		scale := min(room/m.Wide, r.H/m.High)
		left, top := (r.W-m.Wide*scale)/2, (r.H-m.High*scale)/2
		put := func(p [2]float64) [2]float64 { return [2]float64{left + p[0]*scale, top + p[1]*scale} }
		all := func(of [][2]float64) (at [][2]float64) {
			for _, p := range of {
				at = append(at, put(p))
			}
			return at
		}
		for _, p := range s.Parts {
			fill := looks[p.Role].fill
			for _, shape := range p.Shapes {
				out = append(out, leaves.Poly{At: all(joined(shape)), Fill: &fill})
				for _, ring := range append([][]shaped.Point{shape.Outline}, shape.Holes...) {
					at := make([][2]float64, 0, len(ring)+1)
					for _, q := range ring {
						at = append(at, put(q))
					}
					out = append(out, leaves.Poly{At: append(at, at[0]), Edge: line})
				}
			}
		}
		for _, f := range s.Flows {
			hue := ""
			if f.Of != machines.Bare {
				hue = looks[f.Of].fill.Hue
			}
			at := make([][2]float64, len(f.At))
			for i, p := range f.At {
				at[i] = put(p)
			}
			out = append(out, arrow(at, hue, thick)...)
		}
		if !named {
			return out
		}
		var labels []leaves.Label
		for _, l := range s.Labels {
			labels = append(labels, leaves.Label{Words: l.Words, Right: l.Right, To: put(l.To)})
		}
		return append(out, leaves.Named(r, labels, from, r.H-foot, side-10)...)
	}
}

// machine is the page of one: cut open at one of its stages where it is drawn, else as any thing (FR-039).
func (b *Book) machine(at leaves.Link) (leaves.Leaf, bool) {
	m := mechanism(at.ID)
	if m == nil {
		return b.thing(machine, at.ID, b.all(machine), nil)
	}
	of := b.one(machine, at.ID)
	n := (len(m.Stages) - 1) / 2
	if v, err := strconv.Atoi(at.With); err == nil && v > 0 && v <= len(m.Stages) {
		n = v - 1
	}
	stage := m.Stages[n]
	to := func(n int) leaves.Act {
		return leaves.To(leaves.Link{Subject: Pod, Place: leaves.Place{View: machineView, ID: at.ID, With: figure(n + 1)}})
	}
	all := leaves.Grid{Across: len(m.Stages), Low: 160, Most: 300, Px: 32, Gap: 14}
	for i, s := range m.Stages {
		card := leaves.Card{Name: fmt.Sprintf("%d. %s", i+1, s.Name), Draw: cut(m, s, false)}
		if i != n {
			card.Act = to(i)
		}
		all.Cards = append(all.Cards, card)
	}
	left := flat([]leaves.Block{bar(fmt.Sprintf("Stage %d of %d: %s", n+1, len(m.Stages), stage.Name), ""), leaves.Draw{What: cut(m, stage, true), Low: 560, Weight: 3}}, keyed(stage, 3), []leaves.Block{says(stage.Says)})
	facts := leaves.Facts{}
	for _, f := range of.Facts {
		facts.Rows = append(facts.Rows, [2]string{f.Name, f.Value})
	}
	right := []leaves.Block{leaves.Say{Words: of.Says()}}
	warm := b.warmths(at.ID)
	if len(warm) == 0 { // the buttons at the foot lead to them all the same
		right = append([]leaves.Block{bar("All its stages", ""), all}, right...)
	}
	if len(facts.Rows) > 0 {
		right = append(right, facts)
	}
	right = flat(append(right, warm...), []leaves.Block{says(notScale)}, b.pages.See("See also", of.See...))
	out := leaves.Leaf{Title: m.Name + ", cut open", Kind: compendium.Schematic, Credit: drawn + " " + m.After + " Words: " + compendium.Tellers(of.Words) + "."}
	if n > 0 {
		out.Foot = append(out.Foot, leaves.Button{Label: "Stage back", Act: to(n - 1)})
	}
	if n < len(m.Stages)-1 {
		out.Foot = append(out.Foot, leaves.Button{Label: "Stage on", Act: to(n + 1)})
	}
	return b.own(machine, of, b.drawnOnes(), beside(out, 1.6, left, right)), true
}

// drawnOnes are the machines that are cut open.
func (b *Book) drawnOnes() []*almanac.Thing {
	return b.Almanac.Of(machine).Where(func(t *almanac.Thing) bool { return mechanism(t.ID) != nil })
}

// warmths is how warm dark chocolate is kept while it is tempered, source by source, on the page of that
// machine.
func (b *Book) warmths(id string) []leaves.Block {
	if id != "temperer" {
		return nil
	}
	table := leaves.Table{Heads: []string{"Dark chocolate", "melt", "cool", "work"}, Shares: []float64{2.4, 1, 1, 1}, Low: 56, Most: 72}
	for _, t := range b.Sets.Temper {
		if t.Name == dark55 || t.Name == "Dark chocolate" {
			table.Rows = append(table.Rows, []string{b.sourced(t.Source), spanned(t.Melt), spanned(t.Cool), spanned(t.Work)})
		}
	}
	return []leaves.Block{bar("How warm? By source, °C", ""), table, says("The patent names no temperature for its zones, so the drawing shows none.")}
}
