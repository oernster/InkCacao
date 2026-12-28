package machines

import (
	"math"
	"slices"
)

// melanger is a turning pan under two stone rollers: from above, then cut through.
func melanger() Machine {
	above := Stage{
		Name: "from above", Says: "The floor turns and carries the paste under the rollers. The guides push it back.",
		Parts: []Part{
			part("pan", Stone, disc(400, 340, 320)).on("under"), part("paste", Chocolate, ring(400, 340, 270, 190)).on("behind"), part("rollers", Stone, box(140, 280, 170, 120), box(490, 280, 170, 120)), part("axle", Steel, box(310, 328, 180, 24)),
			part("guides", Dark, shape(point{250, 130}, point{420, 110}, point{420, 124}, point{256, 146}), shape(point{380, 556}, point{550, 536}, point{556, 550}, point{382, 572})),
		},
		Flows:  []Flow{flow(Bare, round(400, 340, 300, 200, 250)...), flow(Bare, round(400, 340, 300, 20, 70)...)},
		Labels: []Label{left("granite roller", 200, 340), left("guide", 300, 130), left("turning pan", 130, 480), right("axle, held still", 440, 340), right("paste", 560, 200), right("the pan turns this way", 560, 594)},
	}
	cut := Stage{
		Name: "cut through", Says: "The rollers turn only because the floor moves under them. The paste is crushed where they touch.",
		Parts: []Part{
			part("pan", Stone, shape(point{70, 330}, point{100, 330}, point{100, 520}, point{700, 520}, point{700, 330}, point{730, 330}, point{730, 560}, point{70, 560})),
			part("paste", Chocolate, box(100, 490, 600, 30)), part("rollers", Stone, box(140, 250, 170, 238), box(490, 250, 170, 238)), part("axle", Steel, box(310, 350, 180, 24)), part("shaft of the floor", Steel, box(385, 562, 30, 100)),
			part("gear", Dark, box(310, 664, 180, 24)),
		},
		Flows:  []Flow{flow(Chocolate, point{400, 480}, point{330, 460}), flow(Chocolate, point{400, 480}, point{470, 460})},
		Labels: []Label{left("granite roller", 200, 300), left("paste, sugar and mass", 124, 504), left("granite floor", 200, 542), right("axle, held still", 440, 362), right("shaft that turns the floor", 402, 610)},
	}
	return Machine{ID: "melanger", Name: "Melanger", After: knapp, Wide: 800, High: 700, Stages: []Stage{above, cut}}
}

// refiner is five rolls, each faster than the one under it.
func refiner() Machine {
	const r = 62
	of := func(gap float64, film bool) []Part {
		rolls, water := part("rolls", Steel), part("water inside", Cold)
		across := 250 + 2*r + gap
		at := []point{{250, 640 - r}}
		for i := range 4 {
			at = append(at, point{across, 640 - r - float64(i)*(2*r+gap)})
		}
		for _, p := range at {
			rolls.Shapes = append(rolls.Shapes, ring(p[0], p[1], r, 14))
			water.Shapes = append(water.Shapes, disc(p[0], p[1], r-15))
		}
		mid := 250 + r + gap/2
		out := []Part{rolls, water, part("paste", Chocolate, shape(point{mid - 60, 500}, point{mid + 10, 500}, point{mid + 6, 540}, point{mid, 560}, point{mid - 12, 540}, point{mid - 30, 518}))}
		if !film {
			return out
		}
		x, y := at[4][0], at[4][1]
		out = append(out, part("scraper", Dark, shape(point{x + r + 14, y - 6}, point{x + r + 120, y - 46}, point{x + r + 120, y - 34}, point{x + r + 18, y + 4})),
			part("flakes", Chocolate, box(560, 220, 40, 8), box(590, 270, 40, 8), box(552, 320, 40, 8), box(588, 372, 40, 8), shape(point{510, 640}, point{560, 600}, point{620, 600}, point{670, 640})))
		for i, p := range at[1:] {
			from, to := 90.0, 270.0
			if i%2 == 1 {
				from, to = -90, 90
			}
			inner := round(p[0], p[1], r+1, from, to)
			slices.Reverse(inner)
			out = append(out, part("film", Chocolate, shape(append(round(p[0], p[1], r+9, from, to), inner...)...)).on("film"))
		}
		return out
	}
	names := []Label{left("lowest roll, set aside", 210, 610), left("paste goes in here", 270, 505), right("five steel rolls", 440, 320), right("water inside them", 390, 580)}
	return Machine{
		ID: "refiner", Name: "Roller refiner", After: knapp, Wide: 760, High: 680,
		Stages: []Stage{
			{Name: "gaps wide", Says: "This one has five rolls. The paste waits over the gap of the two lowest.", Parts: of(26, false), Labels: names},
			{Name: "gaps closed", Says: "Each roll turns faster than the one before. The film clings to the faster roll, climbs and grows thinner. A blade takes it off.", Parts: of(4, true),
				Labels: with(names, right("scraper", 540, 150), left("film that climbs", 322, 330), right("flakes", 600, 620))},
		},
	}
}

// conche is the long one: a trough with a roller pushed to and fro.
func conche() Machine {
	still := []Part{
		part("trough", Stone, shape(point{60, 250}, point{90, 250}, point{100, 400}, point{150, 440}, point{750, 440}, point{800, 400}, point{810, 250}, point{840, 250}, point{840, 480}, point{60, 480})),
		part("steam pipes", Steam, discs(12, point{160, 510}, point{270, 510}, point{380, 510}, point{490, 510}, point{600, 510}, point{710, 510})...), part("foot", Steel, box(60, 530, 780, 30)),
	}
	at := func(x float64, wave ...point) []Part {
		return []Part{
			part("chocolate", Chocolate, shape(wave...)).on("behind"), part("roller", Stone, disc(x, 380, 58)), part("arm", Dark, shape(point{x - 7, 316}, point{440, 70}, point{456, 76}, point{x + 9, 318})),
			part("crank", Steel, ring(450, 50, 42, 10)).on("over"),
		}
	}
	names := []Label{left("arm", 446, 150), left("granite trough", 76, 440), right("crank", 480, 40), right("steam pipes warm it", 710, 510)}
	return Machine{
		ID: "conche", Name: "Conche", After: knapp, Wide: 900, High: 580,
		Stages: []Stage{
			{Name: "to the left", Says: "The arm pushes the roller to the left. The chocolate runs up the curved end.", Flows: []Flow{flow(Bare, point{420, 250}, point{250, 250})},
				Parts:  joined(still, at(220, point{96, 270}, point{130, 268}, point{150, 330}, point{290, 370}, point{500, 390}, point{770, 420}, point{750, 438}, point{150, 438}, point{102, 398})),
				Labels: with(names, left("granite roller", 200, 380), right("chocolate", 560, 420))},
			{Name: "to the right", Says: "The roller comes back. The wave falls over and takes in air. It goes on for hours.", Flows: []Flow{flow(Bare, point{480, 250}, point{650, 250})},
				Parts:  joined(still, at(680, point{804, 270}, point{770, 268}, point{750, 330}, point{610, 370}, point{400, 390}, point{130, 420}, point{150, 438}, point{750, 438}, point{798, 398})),
				Labels: with(names, right("granite roller", 700, 380), left("chocolate", 340, 420))},
		},
	}
}

// ballMill is a vessel of steel balls that arms stir.
func ballMill() Machine {
	const balls, size = 40, 12
	still := []Part{
		part("vessel with its water jacket", Steel, shape(point{150, 120}, point{164, 120}, point{164, 640}, point{536, 640}, point{536, 120}, point{550, 120}, point{550, 654}, point{150, 654})),
		part("water", Cold, box(166, 140, 24, 498), box(510, 140, 24, 498)), part("wall", Steel, shape(point{192, 120}, point{204, 120}, point{204, 612}, point{496, 612}, point{496, 120}, point{508, 120}, point{508, 626}, point{192, 626})),
		part("chocolate", Chocolate, box(206, 180, 288, 430)).on("behind"), part("shaft with arms", Dark, box(340, 60, 20, 520), box(270, 260, 160, 14), box(270, 380, 160, 14), box(270, 500, 160, 14)).on("over"), part("motor", Steel, box(290, 10, 120, 48)),
		part("pump and pipe", Steel, shape(point{556, 600}, point{640, 600}, point{640, 150}, point{500, 150}, point{500, 136}, point{654, 136}, point{654, 614}, point{556, 614})).on("over"),
	}
	rest, turning := part("steel balls", Bare).on("balls"), part("steel balls", Bare).on("balls")
	for i := range balls {
		rest.Shapes = append(rest.Shapes, disc(float64(228+i%10*27), 598-float64(i/10)*27, size))
		k, row := float64(i%5), float64(i/5)
		turning.Shapes = append(turning.Shapes, disc(224+k*61+10*math.Sin(row*2+k), 214+row*52+9*math.Cos(k*2+row), size))
	}
	names := []Label{left("shaft with arms", 280, 266), left("water keeps it at one warmth", 178, 420), right("motor", 400, 30), right("pipe that brings it round again", 646, 400)}
	return Machine{
		ID: "ballmill", Name: "Ball mill", After: "Drawn from words alone; no free section drawing was found.", Wide: 700, High: 670,
		Stages: []Stage{
			{Name: "at rest", Says: "At rest the steel balls lie at the bottom of the chocolate.", Parts: joined(still, []Part{rest}), Labels: with(names, left("steel balls", 230, 580), right("chocolate", 460, 300))},
			{Name: "turning", Says: "The arms stir the balls. Grains are broken between ball and ball while a pump brings the chocolate round again.", Parts: joined(still, []Part{turning}),
				Flows: []Flow{flow(Chocolate, point{560, 607}, point{647, 607}, point{647, 143}, point{520, 143})}, Labels: with(names, left("steel balls", 230, 530), right("chocolate", 470, 330))},
		},
	}
}
