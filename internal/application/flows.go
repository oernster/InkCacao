package application

import (
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"inkcacao/internal/domain/flow"
)

// The dials of how chocolate flows: its warmth, the equation; also which, where one is shown alone.
const (
	warmDial  = "flow.warmth"
	byDial    = "flow.equation"
	whichDial = "flow.chocolate"
)

// The warmths that were measured, in °C.
const (
	coolest, warmest, warmStep, firstWarm = 36, 44, 2, 40
	darkOne                               = 1
)

// flowLooks tell the five chocolates apart, in the order of the data.
var flowLooks = []struct {
	shape leaves.Shape
	hue   string
}{{leaves.Round, leaves.Black}, {leaves.Square, leaves.Orange}, {leaves.Diamond, leaves.Cyan}, {leaves.Up, leaves.Yellow}, {leaves.Down, leaves.Purple}}

func (b *Book) scienceRack(r dials.Rack) {
	r[warmDial] = dials.Dial{Least: coolest, First: firstWarm, Most: warmest, Per: 1, Taps: [][2]int{{warmest, warmStep}}}
	r[byDial] = upTo(len(flow.Names) - 1)
	one := upTo(len(flowLooks) - 1)
	one.First = darkOne
	r[whichDial] = one
	r[beanDial] = upTo(len(b.beans()) - 1)
}

const flowCredit = " Equations fitted by the paper as the speed goes up."

// plotted is a line through what an equation gives over the speeds that were measured, with marks along it.
func plotted(c leaves.Chart, f flow.Fit, by flow.Law, shape leaves.Shape, hue string, shift float64) (out []leaves.Mark) {
	const each, first, apart, dot = 10, 60, 170, 14
	at := func(speed float64) [2]float64 {
		push, _ := f.Stress(by, speed)
		return c.At(speed, push)
	}
	var line [][2]float64
	for speed := flow.Least; speed < flow.Most; speed += each {
		line = append(line, at(speed))
	}
	out = append(out, leaves.Poly{At: append(line, at(flow.Most)), Edge: 5})
	for i := range 3 {
		p := at(first + shift + apart*float64(i))
		out = append(out, leaves.Dot(p[0], p[1], shape, hue, dot)...)
	}
	return out
}

// pushed is the axes of a chart of push against speed that holds some lines.
func pushed(of []flow.Fit, laws []flow.Law) leaves.Axes {
	most := 0.0
	for _, f := range of {
		for _, by := range laws {
			push, _ := f.Stress(by, flow.Most)
			most = max(most, push)
		}
	}
	top, parts := leaves.Nice(most)
	return leaves.Axes{X: [2]float64{0, flow.Most}, Y: [2]float64{0, top}, XTicks: leaves.Ticks(flow.Most, 5), YTicks: leaves.Ticks(top, parts), XName: "how fast it is sheared, per second", YName: "push it takes, pascal", Left: 110}
}

const measuredTo = "It was measured from 1 to 500 per second; nothing is drawn past that."

// fiveFlow is the five chocolates of one paper at one warmth by one equation.
func (b *Book) fiveFlow(d leaves.Reckoner) leaves.Leaf {
	of, by := b.Sets.Flowing(d.At(warmDial)), flow.Law(d.At(byDial))
	chart := leaves.Charted(pushed(of, []flow.Law{by}), func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, f := range of {
			out = append(out, plotted(c, f, by, flowLooks[i].shape, flowLooks[i].hue, 20*float64(i))...)
		}
		return out
	})
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(warmDial, "Warmth", leaves.With("°C")), equation(d)}}}, leaves.Draw{What: chart, Low: 560, Weight: 3}}
	right := flat([]leaves.Block{leaves.Draw{What: stresses(of, by), Low: 330, Most: 460}, says("Every line starts above zero: that is the yield stress. " + measuredTo), says("Another equation gives other numbers for the same chocolate, so a yield stress means little without its equation. " + notYours)},
		b.pages.See("See also", "principle/yield-stress", "principle/lecithin", "principle/conching"))
	return beside(leaves.Leaf{
		Title: "How five chocolates flow", Kind: compendium.WorkedOut, Credit: b.paper(tempered) + ", " + b.licence(tempered) + "." + flowCredit, Middle: back(Science),
		Foot: []leaves.Button{way("One chocolate, three equations", Science, oneFlowView, ""), way("The study", Science, studyView, tempered)},
	}, 1.6, left, right)
}

func equation(d leaves.Reckoner) leaves.Setting {
	s := d.Setting(byDial, "Equation", func(v float64) string { return flow.Names[int(v)] })
	s.Limits = count(len(flow.Names), "equations")
	return s
}

// stresses is the yield stress of each chocolate beside its mark.
func stresses(of []flow.Fit, by flow.Law) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const head, px, drop, aside = 44, 36, 12, 48
		each := (r.H - head) / float64(len(of))
		out = append(out, leaves.Text{Words: "yield stress, Pa", X: r.W, Y: 30, Px: 32, Anchor: leaves.End})
		for i, f := range of {
			y := head + each*(float64(i)+.5)
			out = append(append(out, leaves.Dot(20, y, flowLooks[i].shape, flowLooks[i].hue, 14)...), leaves.Text{Words: strings.Replace(f.Chocolate, " cocoa", "", 1), X: aside, Y: y + drop, Px: px, Room: r.W * .62, Least: 30},
				leaves.Text{Words: leaves.Num(f.Yield(by)), X: r.W, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.End}, leaves.Line(0, y+each/2, r.W, y+each/2, 2, leaves.Grey))
		}
		return out
	}
}

// oneFlows is one chocolate at one warmth with the three equations laid over one another (FR-058).
func (b *Book) oneFlows(d leaves.Reckoner) leaves.Leaf {
	f := b.Sets.Flowing(d.At(warmDial))[d.At(whichDial)]
	laws := []flow.Law{flow.Casson, flow.Bingham, flow.Herschel}
	chart := leaves.Charted(pushed([]flow.Fit{f}, laws), func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, by := range laws {
			out = append(out, plotted(c, f, by, flowLooks[i].shape, flowLooks[i].hue, 40*float64(i))...)
		}
		return out
	})
	which := d.Setting(whichDial, "Chocolate", func(v float64) string {
		return strings.Replace(b.Sets.Flowing(firstWarm)[int(v)].Chocolate, " cocoa", "", 1)
	})
	which.Limits = count(len(flowLooks), "chocolates")
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{which, d.Setting(warmDial, "Warmth", leaves.With("°C"))}}}, leaves.Draw{What: chart, Low: 560, Weight: 3}}
	table := leaves.Draw{Low: 230, Most: 330, What: func(r leaves.Room) (out []leaves.Mark) {
		const head, px, drop, aside = 44, 38, 12, 48
		each := (r.H - head) / float64(len(laws))
		out = append(out, leaves.Text{Words: "yield stress, Pa", X: r.W, Y: 30, Px: 32, Anchor: leaves.End})
		for i, by := range laws {
			y := head + each*(float64(i)+.5)
			out = append(append(out, leaves.Dot(20, y, flowLooks[i].shape, flowLooks[i].hue, 14)...), leaves.Text{Words: flow.Names[by], X: aside, Y: y + drop, Px: px, Room: r.W * .6, Least: 30}, leaves.Text{Words: leaves.Num(f.Yield(by)), X: r.W, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.End})
		}
		return out
	}}
	formulas := leaves.Told{Parts: [][2]string{{"Casson", "The root of the push is the root of the yield stress and the root of viscosity × speed together."}, {"Bingham", "Push = yield stress + viscosity × speed."}, {"Herschel-Bulkley", "Push = yield stress + consistency × speed, the speed raised to a power."}}}
	right := []leaves.Block{table, formulas, says("Three equations, one set of measurements, three yield stresses. " + measuredTo), says(notYours)}
	return beside(leaves.Leaf{Title: "One chocolate, three equations", Kind: compendium.WorkedOut, Credit: b.paper(tempered) + ", " + b.licence(tempered) + "." + flowCredit, Middle: way("Five chocolates", Science, flowView, "")}, 1.5, left, right)
}
