package application

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/measured"
)

// beanDial is the bean whose aroma is charted.
const beanDial = "aroma.bean"

// fiveBeans is the paper of the aroma of five beans.
const fiveBeans = "PMC9961520"

// beans are the names of the five.
func (b *Book) beans() (out []string) {
	for _, c := range b.Sets.Aroma {
		for _, s := range c.Beans {
			if !slices.Contains(out, s.Bean) {
				out = append(out, s.Bean)
			}
		}
	}
	return out
}

// smelt is a compound with how many times over its threshold it stands in a bean.
type smelt struct {
	measured.Compound
	times float64
}

// strongest are the compounds of a bean that a nose can tell, the furthest over their threshold first.
func (b *Book) strongest(bean string, most int) (out []smelt) {
	for _, c := range b.Sets.Aroma {
		if s, found := c.In(bean); found && s.Times >= 1 {
			out = append(out, smelt{c, s.Times})
		}
	}
	slices.SortStableFunc(out, func(a, z smelt) int { return cmp.Compare(z.times, a.times) })
	return out[:min(most, len(out))]
}

// aroma is how far the compounds of a bean stand over the least a nose can tell (FR-059).
func (b *Book) aroma(d leaves.Reckoner) leaves.Leaf {
	const most = 14
	beans := b.beans()
	bean := beans[d.At(beanDial)]
	of := b.strongest(bean, most)
	setting := d.Setting(beanDial, "Bean", func(v float64) string { return beans[int(v)] })
	setting.Limits = count(len(beans), "beans of one study")
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{setting}}}, leaves.Draw{What: b.over(of), Low: 700, Weight: 3}}
	right := flat([]leaves.Block{
		leaves.Name{Name: bean, Under: "the " + figure(len(of)) + " furthest over their threshold"},
		says("A smell is noticed once there is more of it than its threshold. The bar tells how many times over the threshold this bean stood."),
		says("Many times over does not mean many times as strong. The scale goes up tenfold at each line."), says(notYours),
	}, b.pages.See("See also", "principle/aroma", "principle/strecker", "molecule/linalool", "molecule/3-methylbutanal"))
	return beside(leaves.Leaf{
		Title: "Aroma of five beans", Kind: compendium.Measured, Credit: b.paper(fiveBeans) + ", " + b.licence(fiveBeans) + ": fermented and dried beans of five kinds, one laboratory.", Middle: back(Science),
		Foot: []leaves.Button{way("Bean beside bean", Science, beansView, ""), way("What each smells of", Science, smellsView, ""), way("The study", Science, studyView, fiveBeans)},
	}, 1.7, left, right)
}

// over is a bar for each compound on a scale that goes up tenfold.
func (b *Book) over(of []smelt) leaves.Drawing {
	const left, right, foot, px, drop, tens, name, gap = 740, 120, 50, 34, 12, 3, 440, 12
	return func(r leaves.Room) (out []leaves.Mark) {
		base, wide := r.H-foot, r.W-left-right
		each := base / float64(len(of))
		at := func(v float64) float64 { return left + math.Log10(v)/tens*wide }
		for _, v := range []float64{1, 10, 100, 1000} {
			out = append(out, leaves.Line(at(v), 0, at(v), base, 2, leaves.Grey), leaves.Text{Words: leaves.Exact(v), X: at(v), Y: base + 38, Px: 30, Anchor: leaves.Middle})
		}
		for i, s := range of {
			y := each * float64(i)
			line := y + each/2 + drop
			smell, _, _ := strings.Cut(strings.ReplaceAll(s.Odour, "/", ","), ",")
			out = append(out, leaves.Text{Words: s.Compound.Compound, Y: line, Px: px, Looks: leaves.Bold, Room: name - gap, Least: 30}, leaves.Text{Words: strings.ToLower(smell), X: name, Y: line, Px: px, Room: left - name - gap, Least: 30},
				leaves.Box(at(1), y+gap/2, max(at(s.times)-at(1), 4), each-gap, chocoFill, 3), leaves.Text{Words: leaves.Num(s.times), X: at(s.times) + gap, Y: line, Px: px, Looks: leaves.Bold, Halo: true})
			if act := b.pages.Act(told.Ref(molecule + "/" + strings.ToLower(s.Compound.Compound))); act.Does() {
				out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: act})
			}
		}
		return out
	}
}

// beanByBean is every compound in the five beans side by side.
func (b *Book) beanByBean(from int) leaves.Leaf {
	const wide, tall = 12, 20
	beans := b.beans()
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(b.Sets.Aroma), each, from)
		table := leaves.Table{Heads: append([]string{"Compound"}, beans...), Shares: append([]float64{2.4}, slices.Repeat([]float64{1}, len(beans))...), Low: 60, Most: 88}
		for _, c := range b.Sets.Aroma[of.From:of.To] {
			row := []string{c.Compound}
			for _, bean := range beans {
				s, found := c.In(bean)
				switch {
				case !found:
					row = append(row, "not found")
				case s.Times == 0:
					row = append(row, notGiven)
				default:
					row = append(row, leaves.Num(s.Times))
				}
			}
			table.Rows = append(table.Rows, row)
		}
		return []leaves.Block{bar("Times over the least a nose can tell", ""), table, says(notYours)}
	}
	return leaves.Leaf{
		Title: "Bean beside bean", Kind: compendium.Measured, Credit: b.paper(fiveBeans) + ", " + b.licence(fiveBeans) + ".", Middle: way("Aroma", Science, aromaView, ""), Listing: leaves.Listing{Rows: len(b.Sets.Aroma), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}
}
