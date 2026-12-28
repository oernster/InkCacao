package machines

import "remarkablepro-common/domain/outlines"

// mill is two pairs of flat stones, one higher than the other.
func mill() Machine {
	pair := func(x, y float64) []Part {
		const wide, deep, gap = 300, 60, 16
		return []Part{part("turning stone", Stone, box(x, y, wide/2-20, deep), box(x+wide/2+20, y, wide/2-20, deep)), part("still stone", Stone, box(x, y+deep+gap, wide, deep))}
	}
	still := joined([]Part{
		part("hopper", Steel, shape(point{170, 10}, point{330, 10}, point{272, 100}, point{272, 156}, point{260, 156}, point{260, 104}, point{240, 104}, point{240, 156}, point{228, 156}, point{228, 100})),
		part("spindles", Steel, box(238, 306, 24, 200), box(538, 506, 24, 130)), part("gears", Dark, box(180, 510, 140, 26), box(480, 640, 140, 26)),
		part("spout", Steel, shape(point{404, 240}, point{520, 300}, point{520, 312}, point{404, 252})),
	}, pair(100, 170), pair(400, 360))
	film := func(x, y float64) outlines.Shape { return box(x, y+61, 300, 14) }
	names := []Label{left("nib in", 200, 30), left("stone that turns", 130, 200), left("still stone, its grooves cut the other way", 130, 280), left("spindle", 244, 400), right("second pair, lower", 660, 390), right("gears", 600, 652)}
	return Machine{
		ID: "mill", Name: "Stone mill", After: knapp, Wide: 800, High: 700,
		Stages: []Stage{
			{Name: "nib in", Says: "Nib falls into the middle of the upper pair and is rubbed outwards along the grooves.",
				Parts: joined(still, []Part{part("nib", Nib, discs(10, point{250, 60}, point{230, 40}, point{270, 40}, point{250, 100}, point{250, 130}, point{250, 180}, point{250, 208})...).on("over")}), Labels: with(names, right("nib", 270, 40))},
			{Name: "liquid out", Says: "The rubbing warms it until its fat melts. It runs from pair to pair and leaves as cocoa mass.",
				Parts:  joined(still, []Part{part("nib", Nib, discs(10, point{250, 60}, point{230, 40}, point{270, 40}, point{250, 100}, point{250, 180})...).on("over"), part("cocoa mass", Mass, film(100, 170), film(400, 360))}),
				Flows:  []Flow{flow(Mass, point{402, 238}, point{510, 296}, point{550, 350}), flow(Mass, point{702, 430}, point{740, 470}, point{740, 670})},
				Labels: with(names, right("cocoa mass runs on", 470, 278), right("cocoa mass", 740, 560))},
		},
	}
}

// press is four pots one over another and the ram that closes them.
func press() Machine {
	const pots, side, plate, pad = 4, 30, 22, 10
	of := func(name, says string, deep float64, running bool, role Role) Stage {
		s := Stage{Name: name, Says: says, Parts: []Part{
			part("columns of the press", Steel, box(110, 10, 26, 750), box(464, 10, 26, 750)).on("behind"), part("head and foot", Steel, box(90, 10, 420, 36), box(90, 724, 420, 40)),
		}}
		plates, pads, walls, holds := part("grooved plates", Dark), part("cloth pads", Bare), part("walls of the pots", Steel), part("cocoa", role)
		y := 50.0
		var middles []float64
		for range pots {
			at := y + plate
			plates.Shapes = append(plates.Shapes, box(160, y, 280, plate))
			pads.Shapes = append(pads.Shapes, box(160+side, at, 280-2*side, pad), box(160+side, at+pad+deep, 280-2*side, pad))
			holds.Shapes = append(holds.Shapes, box(160+side, at+pad, 280-2*side, deep))
			walls.Shapes = append(walls.Shapes, box(160, at, side-4, deep+2*pad), box(440-side+4, at, side-4, deep+2*pad))
			middles = append(middles, at+pad+deep/2)
			y = at + 2*pad + deep + 4
		}
		plates.Shapes = append(plates.Shapes, box(160, y, 280, 28))
		s.Parts = append(s.Parts, plates, pads, walls, holds, part("ram", Stone, box(240, y+28, 120, 724-y-28)))
		held := "cocoa mass"
		if role == Cake {
			held = "hard cake"
		}
		s.Labels = []Label{left(held, 220, middles[0]), left("cloth pad", 200, middles[1]-deep/2-pad/2), left("ram, pushed up", 260, (y+752)/2), right("grooved plate", 430, middles[1]+deep/2+pad+15), right("wall of the pot", 432, middles[2]), right("column of the press", 480, 700)}
		if running {
			for _, m := range middles {
				s.Flows = append(s.Flows, flow(Butter, point{154, m}, point{146, m + 20}, point{146, 716}), flow(Butter, point{446, m}, point{452, m + 20}, point{452, 716}))
			}
			s.Flows = append(s.Flows, flow(Bare, point{300, 716}, point{300, y + 40}))
			s.Labels = append(s.Labels, right("cocoa butter runs down", 452, middles[3]+60))
		}
		return s
	}
	return Machine{
		ID: "press", Name: "Cocoa press", After: "After section drawings of 1915 and 1920.", Wide: 600, High: 776,
		Stages: []Stage{
			of("full", "Warm liquid mass fills the four pots.", 90, false, Mass),
			of("closing", "The ram lifts, the pots close and the butter passes the cloth.", 58, true, Mass),
			of("closed", "Closed: a hard cake stays in each pot.", 28, false, Cake),
		},
	}
}
