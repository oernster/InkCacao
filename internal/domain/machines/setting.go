package machines

import "remarkablepro-common/domain/outlines"

// temperer is a column of chambers, chocolate over water by turns.
func temperer() Machine {
	one := Stage{
		Name: "one chamber", Says: "In each chamber the chocolate goes outwards under the disc along the cold plate, round the rim and back inwards above it. The blades scrape the plates.",
		Parts: []Part{
			part("plates", Steel, box(40, 200, 236, 20), box(324, 200, 236, 20), box(40, 480, 236, 20), box(324, 480, 236, 20)), part("rim", Steel, box(20, 200, 18, 300), box(562, 200, 18, 300)),
			part("water below", Cold, box(40, 502, 236, 90), box(324, 502, 236, 90)), part("water above", Cold, box(40, 108, 236, 90), box(324, 108, 236, 90)), part("chocolate", Chocolate, box(40, 222, 520, 256)).on("behind"),
			part("disc", Dark, box(100, 340, 170, 20), box(330, 340, 170, 20)).on("over"),
			part("blades", Dark, box(130, 230, 14, 108), box(200, 230, 14, 108), box(386, 230, 14, 108), box(456, 230, 14, 108), box(130, 362, 14, 108), box(200, 362, 14, 108), box(386, 362, 14, 108), box(456, 362, 14, 108)).on("over"),
			part("shaft", Steel, box(284, 60, 32, 580)).on("over"),
		},
		Flows: []Flow{
			flow(Butter, point{270, 640}, point{270, 440}, point{70, 440}, point{70, 270}, point{262, 270}, point{262, 150}), flow(Butter, point{330, 640}, point{330, 440}, point{530, 440}, point{530, 270}, point{338, 270}, point{338, 150}),
		},
		Labels: []Label{left("cold plate", 60, 490), left("water", 80, 550), left("blade", 137, 300), right("disc that turns", 480, 350), right("round the rim", 530, 330), right("shaft", 300, 90), right("up to the next chamber", 338, 170)},
	}
	return Machine{ID: "temperer", Name: "Tempering machine", After: "After United States patent 6,241,377.", Wide: 600, High: 780, Stages: []Stage{column(), one}}
}

func column() Stage {
	const chambers, each, foot = 6, 96, 690
	s := Stage{Name: "the whole column", Says: "Chocolate is pumped in at the foot and climbs past every disc. The water under each chamber cools it, lets crystals form, then warms it again."}
	chocolate, plates, blades := part("chocolate", Chocolate), part("discs", Dark).on("over"), part("blades", Dark).on("over")
	for i, zone := range []struct {
		role Role
		name string
	}{{Cold, "water, cooling"}, {Setting, "water, crystals form"}, {Warm, "water, warming again"}} {
		water := part(zone.name, zone.role)
		for k := range chambers / 3 {
			y := float64(foot - each*(2*i+k+1))
			water.Shapes = append(water.Shapes, box(140, y+60, 320, 32))
			chocolate.Shapes = append(chocolate.Shapes, box(140, y, 320, 56))
			plates.Shapes = append(plates.Shapes, box(170, y+24, 260, 9))
			for _, x := range []float64{195, 245, 340, 390} {
				blades.Shapes = append(blades.Shapes, box(x, y+8, 8, 14), box(x, y+35, 8, 14))
			}
			if k == 0 {
				s.Labels = append(s.Labels, right(zone.name, 440, y+76))
			}
		}
		s.Parts = append(s.Parts, water)
	}
	s.Parts = append(s.Parts, chocolate, plates, blades, part("shaft", Steel, box(288, 60, 24, 620)).on("shaft"), part("motor", Steel, box(235, 10, 130, 48)), part("foot", Steel, box(120, 700, 360, 20)))
	s.Flows = []Flow{flow(Chocolate, point{210, 770}, point{210, 706}), flow(Chocolate, point{464, 130}, point{560, 130})}
	s.Labels = append(s.Labels, left("motor", 250, 34), left("disc that turns, with blades", 190, 335), left("chocolate", 156, 520), left("warm chocolate in", 210, 750), right("tempered, out at the top", 520, 130))
	return s
}

// enrober is a wire belt under a curtain of chocolate.
func enrober() Machine {
	still := []Part{
		part("tank with its water jacket", Steel, shape(point{180, 380}, point{200, 380}, point{230, 560}, point{640, 560}, point{670, 380}, point{690, 380}, point{656, 580}, point{214, 580})),
		part("chocolate in the tank", Chocolate, shape(point{214, 440}, point{656, 440}, point{638, 556}, point{232, 556})), part("trough with a slot", Steel, shape(point{330, 40}, point{344, 40}, point{420, 110}, point{420, 126}, point{408, 126}), shape(point{530, 40}, point{516, 40}, point{440, 110}, point{440, 126}, point{452, 126})),
		part("chocolate in the trough", Chocolate, shape(point{352, 44}, point{508, 44}, point{434, 108}, point{426, 108})), part("rollers of the belt", Dark, disc(110, 340, 22), disc(750, 340, 22)),
		part("wires", Dark, wires(140, 720, 330)...), part("pump and pipe", Steel, shape(point{700, 520}, point{800, 520}, point{800, 20}, point{430, 20}, point{430, 34}, point{786, 34}, point{786, 506}, point{700, 506})).on("behind"),
	}
	curtain := part("curtain", Chocolate, box(421, 130, 18, 196)).on("curtain")
	piece := func(x, coat float64) []Part {
		inner := part("filling", Filling, box(x+coat, 262+coat, 80-2*coat, 60-2*coat))
		if coat == 0 {
			return []Part{inner}
		}
		return []Part{part("its coat", Chocolate, frame(x, 262, 80, 60, coat)), inner}
	}
	names := []Label{left("tank, kept warm by water", 206, 470), left("belt of wire", 160, 333), right("pump and pipe", 793, 300), right("trough with a slot", 500, 60)}
	back := flow(Chocolate, point{690, 513}, point{793, 513}, point{793, 27}, point{540, 27})
	return Machine{
		ID: "enrober", Name: "Enrober", After: "After United States patents of 1915, 1917 and 1933.", Wide: 860, High: 600,
		Stages: []Stage{
			{Name: "before it", Says: "Fillings ride on a belt of wire towards a curtain of chocolate.", Parts: joined(still, []Part{curtain}, piece(160, 0), piece(280, 0)), Flows: []Flow{back, flow(Bare, point{180, 225}, point{330, 225})},
				Labels: with(names, left("filling", 200, 290), right("curtain", 432, 200))},
			{Name: "under it", Says: "The curtain falls over the top and the sides. A sheet of chocolate under the wire coats the bottom. The rest falls into the tank and is pumped up again.",
				Parts: joined(still, []Part{part("curtain", Chocolate, box(421, 130, 18, 128)).on("curtain")}, piece(160, 0), piece(390, 10)), Flows: []Flow{back, flow(Chocolate, point{430, 350}, point{430, 430})},
				Labels: with(names, left("filling", 200, 290), right("coated all round", 466, 290), left("what is left falls through", 430, 390))},
			{Name: "after it", Says: "The belt is shaken: the coat settles and what is too much drips off. The pieces go on to be cooled.", Parts: joined(still, []Part{curtain}, piece(280, 0), piece(520, 8), piece(630, 8)),
				Flows: []Flow{back, flow(Bare, point{560, 225}, point{710, 225})}, Labels: with(names, left("filling", 320, 290), right("coat, settled", 706, 290))},
		},
	}
}

// wires are the wires of a belt, seen from their ends.
func wires(from, to, y float64) (out []outlines.Shape) {
	const each, thick = 24, 8
	for x := from; x <= to; x += each {
		out = append(out, box(x, y, thick, thick))
	}
	return out
}
