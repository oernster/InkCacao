package machines

import "remarkablepro-common/domain/outlines"

// The hollows of the mould: how many, how far apart, how wide and deep, how far their walls lean in.
const (
	hollows             = 4
	firstHollow, across = 130.0, 150.0
	wide, deep, lean    = 120.0, 90.0, 16.0
	under               = 20.0 // the metal below a hollow
)

// filled are the mould at a height with chocolate in its hollows up to a share of their depth.
func filled(y, share float64) []Part {
	const air = 3
	body, chocolate := []point{{100, y}}, part("chocolate", Chocolate)
	for i := range hollows {
		x := firstHollow + across*float64(i)
		body = append(body, point{x, y}, point{x + lean, y + deep}, point{x + wide - lean, y + deep}, point{x + wide, y})
		in, top := lean*(1-share), y+deep*(1-share)
		chocolate.Shapes = append(chocolate.Shapes, shape(point{x + in + air, top}, point{x + wide - in - air, top}, point{x + wide - lean - air, y + deep - air}, point{x + lean + air, y + deep - air}))
	}
	body = append(body, point{730, y}, point{730, y + deep + under}, point{100, y + deep + under})
	return []Part{part("mould", Steel, shape(body...)), chocolate}
}

// mould is a mould on a table that jumps.
func mould() Machine {
	table := []Part{part("table", Steel, box(60, 412, 710, 26)), part("toothed wheels", Dark, disc(200, 486, 46), disc(630, 486, 46)), part("foot", Steel, box(60, 560, 710, 24))}
	names := []Label{left("table", 90, 425), right("toothed wheel", 650, 490), left("mould", 112, 400)}
	bubbles, pieces := part("bubbles", Bare).on("over"), part("chocolate", Chocolate)
	for i := range hollows {
		x := firstHollow + across*float64(i)
		bubbles.Shapes = append(bubbles.Shapes, discs(9, point{x + 40, 340}, point{x + 70, 362}, point{x + 84, 334})...)
		pieces.Shapes = append(pieces.Shapes, shape(point{x + lean, 430}, point{x + wide - lean, 430}, point{x + wide, 520}, point{x, 520}))
	}
	body := filled(0, 1)[0].Shapes[0].Outline
	over := make([]point, len(body))
	for i, p := range body {
		over[i] = point{p[0], 310 - p[1]}
	}
	return Machine{
		ID: "mould", Name: "Mould and shaking table", After: knapp, Wide: 830, High: 600,
		Stages: []Stage{
			{Name: "poured", Says: "Tempered chocolate is poured into the hollows. Air is caught in it.", Parts: joined(filled(300, .82), []Part{bubbles}, table), Flows: []Flow{flow(Chocolate, point{190, 130}, point{190, 290})},
				Labels: with(names, right("chocolate", 640, 370), right("bubbles", 664, 334))},
			{Name: "shaken", Says: "The wheels make the table jump. The bubbles rise and the chocolate lies level.", Parts: joined(filled(300, .72), table), Flows: []Flow{flow(Bare, point{40, 460}, point{40, 390}), flow(Bare, point{790, 460}, point{790, 390})},
				Labels: with(names, right("chocolate, level", 640, 370))},
			{Name: "turned out", Says: "Cooled, the chocolate shrinks a little and lets go. The mould is turned over.",
				Parts: []Part{part("mould, turned over", Steel, shape(over...)), pieces, part("table", Steel, box(60, 524, 710, 26))}, Flows: []Flow{flow(Bare, point{415, 330}, point{415, 415})},
				Labels: []Label{left("mould, turned over", 120, 210), left("table", 90, 536), right("finished pieces", 640, 480)}},
		},
	}
}

// bloom is a piece of chocolate close to its surface.
func bloom() Machine {
	const grains, row, half, surface = 24, 8, 22.0, 258.0
	sugar, cocoa := part("sugar", Sugar), part("cocoa", Cake)
	for i := range grains {
		x, y := 80+float64(i%row)*88, 310+float64(i/row)*100
		if (i+i/row)%2 == 0 {
			sugar.Shapes = append(sugar.Shapes, box(x-half, y-half, 2*half, 2*half))
		} else {
			cocoa.Shapes = append(cocoa.Shapes, disc(x, y, half))
		}
	}
	piece := []Part{part("cocoa butter", Butter, box(40, 260, 720, 330)).on("behind"), sugar, cocoa}
	fat, dried := part("crystals of fat", Butter), part("grains of sugar", Sugar)
	for i := range 9 {
		x := 60 + float64(i)*42
		fat.Shapes = append(fat.Shapes, shape(point{x, surface}, point{x + 8, 200 - float64(i%3)*14}, point{x + 16, surface}))
	}
	for i := range 6 {
		dried.Shapes = append(dried.Shapes, box(470+float64(i)*46, 238, 18, 18))
	}
	drop := part("water", Cold, append([]outlines.Shape{disc(240, 122, 48)}, shape(point{460, 234}, point{500, 222}, point{690, 222}, point{740, 234}))...).on("over")
	bloomed := []Part{fat, dried}
	names := []Label{left("cocoa butter", 60, 400), left("sugar", 80, 510), right("cocoa", 696, 510)}
	return Machine{
		ID: "bloom", Name: "Bloom, close to", After: "Drawn from the words of papers.", Wide: 800, High: 610,
		Stages: []Stage{
			{Name: "fresh", Says: "Sugar and cocoa lie in cocoa butter; the surface is even and shines.", Parts: piece, Labels: with(names, right("even surface", 700, 262))},
			{Name: "bloomed", Says: "Left: fat has moved up and set as crystals. Right: water wet the surface, took sugar, dried and left it.", Parts: joined(piece, bloomed), Labels: with(names, left("crystals of fat", 150, 230), right("sugar left behind", 690, 246))},
			{Name: "a drop of water", Says: "On bloom of fat a drop stays a drop. On bloom of sugar it goes flat and spreads.", Parts: joined(piece, bloomed, []Part{drop}), Labels: with(names, left("the drop stands", 210, 120), right("the drop spreads", 700, 228))},
		},
	}
}
