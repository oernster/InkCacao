package machines

const knapp = "After section drawings and words of 1915 and 1920."

// roaster is a drum over a gas flame, cut along its axle.
func roaster() Machine {
	still := []Part{
		part("casing", Steel, frame(120, 130, 620, 520, 26)), part("barrel", Dark, frame(200, 230, 460, 220, 14)), part("burner", Dark, box(260, 560, 340, 22)),
		part("hopper", Steel, shape(point{230, 10}, point{390, 10}, point{340, 90}, point{340, 126}, point{280, 126}, point{280, 90})),
		part("axle", Steel, box(60, 332, 140, 16), box(660, 332, 140, 16)).on("over"),
	}
	flames := part("gas flame", Flame, shape(point{300, 556}, point{322, 490}, point{344, 556}), shape(point{408, 556}, point{430, 480}, point{452, 556}), shape(point{516, 556}, point{538, 490}, point{560, 556}))
	pump := part("air pump", Steel, ring(800, 90, 48, 12))
	heap := part("beans", Bean, shape(point{216, 434}, point{216, 400}, point{330, 372}, point{470, 366}, point{600, 384}, point{644, 402}, point{644, 434}))
	thrown := part("beans", Bean, append(discs(13, point{260, 290}, point{330, 262}, point{410, 300}, point{490, 266}, point{570, 300}, point{610, 350}, point{370, 340}, point{300, 350}),
		shape(point{216, 434}, point{216, 414}, point{420, 392}, point{644, 372}, point{644, 434}))...)
	chute := part("chute", Steel, shape(point{744, 420}, point{860, 520}, point{860, 540}, point{744, 440}))
	leaving := part("beans", Bean, append(discs(13, point{780, 424}, point{820, 458}, point{856, 496}, point{878, 560}, point{878, 610}), shape(point{216, 434}, point{216, 424}, point{470, 412}, point{644, 396}, point{644, 434}))...)
	names := []Label{left("hopper for the beans", 250, 40), left("barrel", 206, 260), left("casing that holds the warmth", 132, 560), right("axle that turns it", 780, 340), right("gas burner", 580, 570)}
	return Machine{
		ID: "roaster", Name: "Drum roaster", After: knapp, Wide: 900, High: 670,
		Stages: []Stage{
			{Name: "filled", Says: "The barrel is filled through the hopper and is still cold.", Parts: joined(still, []Part{heap, pump}), Flows: []Flow{flow(Bean, point{310, 40}, point{310, 370})},
				Labels: with(names, right("beans", 560, 410))},
			{Name: "turning", Says: "The barrel turns over the flame. Warmed air is drawn through it.", Parts: joined(still, []Part{thrown, flames, pump}),
				Flows:  []Flow{flow(Bare, point{180, 610}, point{170, 300}, point{170, 190}, point{690, 190}, point{690, 90}, point{745, 90})},
				Labels: with(names, right("air pump", 800, 90), right("beans, tumbling", 610, 350), left("warmed air", 170, 400))},
			{Name: "emptied", Says: "The flame is out. The beans leave at the end of the barrel.", Parts: joined(still, []Part{leaving, chute, pump}), Labels: with(names, right("beans out", 878, 560))},
		},
	}
}

// winnower is two cones that break the beans and a wind that parts nib from shell.
func winnower() Machine {
	still := []Part{
		part("hopper", Steel, shape(point{60, 10}, point{240, 10}, point{190, 90}, point{110, 90})), part("cones", Dark, disc(112, 140, 36), disc(190, 140, 36)),
		part("screen", Steel, shape(point{70, 200}, point{330, 250}, point{330, 264}, point{70, 214})), part("fan", Steel, ring(60, 380, 50, 12)), part("walls between the heaps", Steel, box(470, 560, 14, 120), box(650, 560, 14, 120), box(290, 560, 14, 120), box(290, 684, 570, 14)),
		part("dust chamber", Steel, shape(point{700, 60}, point{880, 60}, point{880, 74}, point{714, 74}, point{714, 220}, point{700, 220})),
	}
	nibs := func(at ...point) Part { return part("nib", Nib, discs(12, at...)...) }
	shells := func(at ...point) Part {
		p := part("shell", Shell)
		for _, a := range at {
			p.Shapes = append(p.Shapes, shape(point{a[0] - 18, a[1]}, point{a[0], a[1] - 8}, point{a[0] + 18, a[1]}, point{a[0], a[1] + 8}))
		}
		return p
	}
	names := []Label{left("beans in", 90, 30), left("two cones break them", 90, 140), left("screen sorts the pieces", 180, 226), left("fan", 60, 380), right("chamber for the dust", 860, 66)}
	return Machine{
		ID: "winnower", Name: "Winnower", After: knapp, Wide: 900, High: 710,
		Stages: []Stage{
			{Name: "fan off", Says: "With the fan off, nib and shell fall together into one heap.",
				Parts: joined(still, []Part{nibs(point{370, 300}, point{370, 400}, point{370, 500}, point{330, 670}, point{360, 670}, point{390, 670}, point{420, 670}, point{360, 630}, point{390, 630}),
					shells(point{376, 350}, point{376, 450}, point{376, 600})}), Labels: with(names, right("nib and shell mixed", 390, 630))},
			{Name: "fan on", Says: "The wind parts them: nib falls nearest, heavy shell further, light shell furthest. Dust goes up.",
				Parts: joined(still, []Part{nibs(point{366, 310}, point{372, 400}, point{378, 500}, point{330, 670}, point{360, 670}, point{390, 670}, point{420, 670}, point{446, 670}, point{360, 634}, point{390, 634}, point{420, 634}),
					shells(point{430, 340}, point{500, 440}, point{540, 540}, point{530, 670}, point{580, 670}, point{620, 670}, point{556, 640}, point{600, 640}), part("light shell", Bare, discs(7, point{560, 350}, point{640, 430}, point{700, 510}, point{700, 672}, point{730, 672}, point{760, 672}, point{790, 672}, point{716, 650}, point{746, 650}, point{776, 650})...)}),
				Flows:  []Flow{flow(Bare, point{120, 380}, point{300, 380}), flow(Bare, point{560, 300}, point{790, 260}, point{800, 120})},
				Labels: with(names, left("nib", 340, 670), right("heavy shell", 600, 640), right("light shell", 776, 650), left("wind", 200, 380))},
		},
	}
}
