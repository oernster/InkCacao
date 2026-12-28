package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkcacao/internal/domain/measured"
)

// tempered is the paper whose temperatures are drawn; the names of the chocolates in it that a page speaks of.
const (
	tempered = "PMC8621481"
	milk36   = "Milk, 36.5%"
	dark55   = "Dark, 55.5%"
)

// spanned is a range as a page writes it; one figure where both ends are the same.
func spanned(v [2]float64) string {
	if v[0] == v[1] {
		return leaves.Exact(v[0])
	}
	return leaves.Exact(v[0]) + " to " + leaves.Exact(v[1])
}

// sourced is the name of a source: a paper by its first author where it is held, else as it is written.
func (b *Book) sourced(source string) string {
	if b.one(study, source) != nil {
		return b.paper(source)
	}
	return source
}

func middle(v [2]float64) float64 { return (v[0] + v[1]) / 2 }

// temperTable is the temperatures of some chocolates; mark is the one that stands out.
func (b *Book) temperTable(of []measured.Temper, mark string, name func(measured.Temper) string) leaves.Table {
	table := leaves.Table{Heads: []string{"Chocolate", "melt", "cool", "work"}, Shares: []float64{1.5, 1, 1.1, 1.1}, Mark: mark, Low: 54, Most: 80}
	for _, t := range of {
		table.Rows = append(table.Rows, []string{name(t), spanned(t.Melt), spanned(t.Cool), spanned(t.Work)})
	}
	return table
}

func named(t measured.Temper) string { return t.Name }

// tempering is one chocolate melted, cooled and warmed again, drawn against a time with no scale (FR-052).
func (b *Book) tempering(d leaves.Reckoner) leaves.Leaf {
	all := b.Sets.Of(tempered)
	t := all[d.At(temperDial)]
	setting := d.Setting(temperDial, "Chocolate", func(v float64) string { return all[int(v)].Name })
	setting.Limits = count(len(all), "chocolates of one paper")
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{setting}}}, leaves.Draw{What: b.course(t), Low: 560, Weight: 3}, says("Melting wipes out every crystal. Cooling lets several forms begin. Warming again melts the lower ones and leaves mostly form V."), aside("Drawn to explain; no measured curve was found.")}
	right := flat([]leaves.Block{bar("One source, °C", ""), b.temperTable(all, t.Name, named), leaves.Say{Words: b.words(principle, "tempering", 3)}},
		b.pages.See("See also", "technique/t-seed", "technique/t-table", "machine/temperer", "page/working"))
	out := beside(leaves.Leaf{
		Title: "Tempering, step by step", Kind: compendium.Schematic, Credit: "Temperatures: " + b.paper(tempered) + ", " + b.licence(tempered) + ". " + drawn + " Time has no scale.", Middle: back(Crystals),
		Foot: []leaves.Button{way("Seeding", Workshop, techniqueView, "t-seed"), way("Marble slab", Workshop, techniqueView, "t-table"), way("Other sources", Crystals, othersView, "")},
	}, 1.4, left, right)
	return out
}

// course is the line of a tempering, with the band in which form V melts.
func (b *Book) course(t measured.Temper) leaves.Drawing {
	const cold, hot, low, step, left, foot, start, outer, inner, round, px = 18, 60, 20, 10, 90, 54, 22, 14, 7, 25, 40
	five := [2]float64{}
	for _, f := range b.Sets.Forms {
		if f.Form == "V" {
			five = f.Range
		}
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		base, wide := r.H-foot, r.W-left-10
		at := func(a, v float64) [2]float64 {
			return [2]float64{left + a*wide, base - (v-cold)/(hot-cold)*(base-10)}
		}
		for v := low; v <= hot; v += step {
			y := at(0, float64(v))[1]
			out = append(out, leaves.Line(left, y, r.W, y, 2, leaves.Grey), leaves.Text{Words: figure(v), X: left - 12, Y: y + 11, Px: 32, Anchor: leaves.End})
		}
		over, under := at(0, five[1])[1], at(0, five[0])[1]
		out = append(out, leaves.Box(left, over, wide, under-over, leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}, 2))
		m, c, w := middle(t.Melt), middle(t.Cool), middle(t.Work)
		line := [][2]float64{at(0, start), at(.16, m), at(.34, m), at(.54, c), at(.66, c), at(.76, w), at(1, w)}
		out = append(out, leaves.Poly{At: line, Edge: outer}, leaves.Poly{At: line, Edge: inner, Ink: leaves.Red}, leaves.Poly{At: [][2]float64{{left, 0}, {left, base}, {r.W, base}}, Edge: 5})
		for i, p := range []struct {
			across, at, down float64
			words            string
			of               [2]float64
		}{{.25, m, -36, "melt", t.Melt}, {.56, c, 58, "cool", t.Cool}, {.82, w, 58, "work", t.Work}} {
			q := at(p.across, p.at)
			x := q[0] - 90
			out = append(out, leaves.Disc{X: x, Y: q[1] + p.down - 12, R: round, Fill: white, Edge: 4}, leaves.Text{Words: figure(i + 1), X: x, Y: q[1] + p.down, Px: 34, Looks: leaves.Bold, Anchor: leaves.Middle},
				leaves.Text{Words: p.words + ", " + spanned(p.of), X: x + 36, Y: q[1] + p.down, Px: px, Looks: leaves.Bold, Halo: true, Room: r.W - x - 40, Least: 30})
		}
		return append(out, leaves.Text{Words: "form V melts, " + spanned(five) + " °C", X: r.W - 8, Y: over - 14, Px: 34, Looks: leaves.Bold, Anchor: leaves.End, Halo: true}, leaves.Text{Words: "time, with no scale", X: r.W, Y: base + 42, Px: 34, Looks: leaves.Slanted, Anchor: leaves.End}, leaves.Text{Words: "°C", X: left + 14, Y: 34, Px: 34, Looks: leaves.Bold})
	}
}

// otherSources is what every source gives, each by its name.
func (b *Book) otherSources() leaves.Leaf {
	by := func(t measured.Temper) string { return t.Name + ": " + b.sourced(t.Source) }
	table := b.temperTable(b.Sets.Temper, "", by)
	table.Shares, table.Low, table.Most = []float64{2.4, 1, 1, 1}, 70, 100
	return both(leaves.Leaf{Title: "Tempering, by source", Kind: compendium.Sourced, Credit: "Papers: CC BY 4.0. Wikipedia and Wikibooks: CC BY-SA 4.0.", Middle: way("Tempering", Crystals, temperingView, "")},
		bar("How warm, in °C", ""), table, says("The sources do not agree and no average is taken. A chocolate with other fats or more milk wants other temperatures; its maker's own are the ones to follow."))
}

// working is why a working temperature is no melting point (FR-051).
func (b *Book) working() leaves.Leaf {
	melts := leaves.Table{Heads: []string{"Form of cocoa butter", "melts at, °C"}, Shares: []float64{1.6, 1}, Low: 60, Most: 90}
	for _, f := range b.Sets.Forms {
		melts.Rows = append(melts.Rows, []string{"Form " + f.Form, spanned(f.Range)})
	}
	works := leaves.Table{Heads: []string{"Chocolate", "is worked at, °C"}, Shares: []float64{1.6, 1}, Low: 60, Most: 90}
	for _, t := range b.Sets.Of(tempered) {
		works.Rows = append(works.Rows, []string{t.Name, spanned(t.Work)})
	}
	left := []leaves.Block{bar("Melting: cocoa butter on its own", ""), melts, says("A melting point tells where one form of the fat is gone.")}
	right := flat([]leaves.Block{bar("Working: a whole chocolate", ""), works, says("A working temperature tells how warm a chocolate is held while it is poured: warm enough to flow, cool enough that crystals of form V stay in it.", "It is set by whoever works the chocolate; it is not where anything melts.")},
		b.pages.See("See also", "form/V", "page/tempering", "principle/melting"))
	return beside(leaves.Leaf{Title: "Melting is not working", Kind: compendium.Sourced, Credit: "Melting: " + meltingPapers + ". Working: " + b.paper(tempered) + ". All CC BY 4.0.", Middle: back(Crystals)}, 1, left, right)
}
