package machines

import (
	"testing"

	"remarkablepro-common/domain/outlines"
)

// NFR-GEOMETRY-001: at no stage of a machine does a part lie over another of its plane by more than a drawn line.
func TestNoPartLiesOverAnother(t *testing.T) {
	t.Parallel()
	for _, m := range All {
		for _, s := range m.Stages {
			if deep, a, b := s.Clash(); deep > Line {
				t.Errorf("%s, %s: %q lies %.1f within %q", m.ID, s.Name, a, deep, b)
			}
		}
	}
}

// The guard sees a part that lies over another and lets one of another plane be.
func TestTheGuardSeesAClash(t *testing.T) {
	t.Parallel()
	s := Stage{Parts: []Part{part("a", Steel, box(0, 0, 100, 100)), part("b", Steel, box(50, 50, 100, 100))}}
	if deep, _, _ := s.Clash(); deep != 50 {
		t.Errorf("a clash of 50 is seen as %v", deep)
	}
	s.Parts[1] = s.Parts[1].on("over")
	if deep, _, _ := s.Clash(); deep != 0 {
		t.Errorf("another plane clashes by %v", deep)
	}
}

// FR-039: each machine has two stages at the least, every one of them within its box, with words and with labels that
// stand on it.
func TestEveryStageIsWhole(t *testing.T) {
	t.Parallel()
	for _, m := range All {
		if len(m.Stages) < 2 || m.Name == "" || m.After == "" {
			t.Errorf("%s has %d stages", m.ID, len(m.Stages))
		}
		within := func(p outlines.Point) bool { return p[0] >= 0 && p[1] >= 0 && p[0] <= m.Wide && p[1] <= m.High }
		for _, s := range m.Stages {
			var all []outlines.Point
			for _, p := range s.Parts {
				for _, o := range p.Shapes {
					all = append(all, o.Outline...)
				}
			}
			for _, f := range s.Flows {
				all = append(all, f.At...)
			}
			for _, l := range s.Labels {
				all = append(all, l.To)
			}
			for _, p := range all {
				if !within(p) {
					t.Errorf("%s, %s: %v is outside the box", m.ID, s.Name, p)
				}
			}
			if s.Name == "" || s.Says == "" || len(s.Labels) < 3 || len(s.Roles()) < 2 {
				t.Errorf("%s, %q wants words, labels or parts", m.ID, s.Name)
			}
		}
	}
	if One("press") == nil || One("press").Name != "Cocoa press" || One("kettle") != nil {
		t.Error("a machine is not found by its ID")
	}
}
