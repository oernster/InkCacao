package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/measured"
	"inkcacao/internal/domain/mixed"
)

// worked is a page of an experiment: its settings and results, what it draws and what it says of itself.
type worked struct {
	title, credit string
	share         float64
	set, drawn    []leaves.Block
	says          []leaves.Block
	see           []told.Ref
	foot          []leaves.Button
}

func (b *Book) worked(w worked) leaves.Leaf {
	under := flat(w.says, b.pages.See("See also", w.see...))
	return leaves.Leaf{
		Title: w.title, Kind: compendium.WorkedOut, Credit: w.credit, Middle: compendium.Lab(Laboratory), Foot: w.foot,
		Wide: []leaves.Column{{Share: 1, Blocks: flat(w.set, under)}, {Share: w.share, Blocks: w.drawn}}, Tall: flat(w.set, w.drawn, under),
	}
}

func again(of ...string) leaves.Button {
	return leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(of...)}
}

// percentage is the share of a chocolate that comes from the bean (FR-084).
func (b *Book) percentage(d leaves.Reckoner) leaves.Leaf {
	of := mixed.Bar{Mass: d.In(massDial), Butter: d.In(butterDial), Powder: d.In(powderDial), Sugar: d.In(sugarDial), Milk: d.In(milkDial)}
	set := func(dial, label string) leaves.Setting { return d.Setting(dial, label, compendium.Grams) }
	settings := leaves.Settings{Rows: [][]leaves.Setting{{set(massDial, "Cocoa mass")}, {set(butterDial, "Cocoa butter"), set(powderDial, "Cocoa powder")}, {set(sugarDial, "Sugar"), set(milkDial, "Milk powder")}}}
	powder, milk := leaves.Fill{Hue: leaves.Orange, Pattern: "level"}, milkFill
	drawn := []leaves.Block{bar("One hundred squares", "")}
	if cocoa, known := of.Cocoa(); known {
		drawn = append(drawn, leaves.Draw{What: compendium.Hundred([]compendium.Share{{Of: of.Share(of.Mass), Fill: black}, {Of: of.Share(of.Butter), Fill: butterFill}, {Of: of.Share(of.Powder), Fill: powder}, {Of: of.Share(of.Sugar), Fill: sugarFill}, {Of: of.Share(of.Milk), Fill: milk}}), Low: 300, Weight: 1},
			leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: black, Words: "cocoa mass"}, {Fill: butterFill, Words: "cocoa butter"}, {Fill: powder, Words: "cocoa powder"}, {Fill: sugarFill, Words: "sugar"}, {Fill: milk, Words: "milk powder"}}},
			leaves.Big{Label: "From the bean", Value: leaves.Num(cocoa) + "%"})
	} else {
		drawn = append(drawn, leaves.Warn{Title: "No percentage is given", Words: "Nothing goes in yet."})
	}
	return b.worked(worked{
		title: "Cocoa percentage", credit: compendium.OnTheTablet + " Cocoa % = 100 × (mass + butter + powder) ÷ everything.", share: 1.25, set: []leaves.Block{settings}, drawn: drawn,
		says: []leaves.Block{says("Mass and butter both come from the bean, so both count. A bar of 70% can be mostly mass or hold much more butter: the number does not tell which."), says("What a label may say follows the law of its country.")},
		see:  []told.Ref{"kind/dark", "page/law", "page/inside"}, foot: []leaves.Button{again(massDial, butterDial, powderDial, sugarDial, milkDial)},
	})
}

// ganache is chocolate and cream by a ratio, set by the whole, by the chocolate or by the cream (FR-085).
func (b *Book) ganache(d leaves.Reckoner) leaves.Leaf {
	parts, by := d.In(ratioDial), d.At(ganacheDial)
	ways := []struct {
		dial, label, set string
		of               func(parts, grams float64) mixed.Ganache
	}{{wholeDial, "Ganache in all", "Set the whole", mixed.Whole}, {darkDial, "Chocolate", "Set the chocolate", mixed.WithChocolate}, {creamDial, "Cream", "Set the cream", mixed.WithCream}}
	of := ways[by].of(parts, d.In(ways[by].dial))
	ratio := d.Setting(ratioDial, "Chocolate to cream", func(v float64) string { return leaves.Num(v) + " to 1" })
	results := []leaves.Big{{Label: "In all", Value: compendium.Grams(of.All()), Fill: leaves.White}, {Label: "Chocolate", Value: compendium.Grams(of.Chocolate)}, {Label: "Cream", Value: compendium.Grams(of.Cream), Fill: leaves.Cyan}}
	set := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{ratio}, {d.Setting(ways[by].dial, ways[by].label, compendium.Grams)}}}}
	var foot []leaves.Button
	for i, w := range ways {
		if i != by {
			set, foot = append(set, results[i]), append(foot, chosen(w.set, ganacheDial, i))
		}
	}
	return b.worked(worked{
		title: "Ganache", credit: compendium.OnTheTablet + " Ratios: Lapčíková and others, 2024, CC BY 4.0.", share: 1, set: set, drawn: []leaves.Block{bar("By weight", ""), leaves.Draw{What: twoMasses(of), Low: 500, Weight: 1}},
		says: []leaves.Block{says("A paper of 2024 calls 2 to 1 best for dark chocolate and 2.5 to 1 or 3 to 1 for milk and white. A drink, a glaze and a filling each want their own.")},
		see:  []told.Ref{"sweet/ganache", "sweet/truffle", "fault/f-split"}, foot: append(foot, again(ratioDial, wholeDial, darkDial, creamDial, ganacheDial)),
	})
}

// twoMasses are the chocolate and the cream side by side on one scale.
func twoMasses(g mixed.Ganache) leaves.Drawing {
	const foot, head, px, wide, first, apart = 60, 70, 44, .35, .1, .45
	return func(r leaves.Room) (out []leaves.Mark) {
		top := max(g.Chocolate, g.Cream)
		for i, m := range []struct {
			name string
			of   float64
			fill leaves.Fill
		}{{"Chocolate", g.Chocolate, chocoFill}, {"Cream", g.Cream, waterFill}} {
			x, high := r.W*(first+apart*float64(i)), (r.H-foot-head)*m.of/top
			middle := x + r.W*wide/2
			out = append(out, leaves.Box(x, r.H-foot-high, r.W*wide, high, m.fill, 5), leaves.Text{Words: m.name, X: middle, Y: r.H - 12, Px: px, Anchor: leaves.Middle},
				leaves.Text{Words: compendium.Grams(m.of), X: middle, Y: r.H - foot - high - 16, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		return out
	}
}

// offeredFoods are the foods with a figure for both of the two, the darkest bar of the American table first.
func (b *Book) offeredFoods() (out []measured.Food) {
	for _, f := range b.Figures {
		switch {
		case f.Theobromine == nil || f.Caffeine == nil:
		case f.Food == seventy && f.Table == americanTable:
			out = append([]measured.Food{f}, out...)
		default:
			out = append(out, f)
		}
	}
	return out
}

// amount is how much of the two is in a piece that is weighed (FR-086, FR-088).
func (b *Book) amount(d leaves.Reckoner) leaves.Leaf {
	f, grams := b.offeredFoods()[d.At(pieceDial)], d.In(portionDial)
	food := []leaves.Block{leaves.Name{Name: f.Food, Under: f.Table}, leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(portionDial, "Your piece", compendium.Grams)}}}}
	about := func(name string, v *measured.Value, fill string) leaves.Block {
		return leaves.Big{Label: name + ", about", Value: leaves.Digits(measured.Within(v.Value, grams), 3) + " mg", Fill: fill}
	}
	drawn := []leaves.Block{bar("In your piece, milligrams", ""), leaves.Draw{What: inPiece(f, grams), Low: 380, Weight: 1}, about("Theobromine", f.Theobromine, leaves.Orange), about("Caffeine", f.Caffeine, leaves.Cyan)}
	facts := leaves.Facts{Rows: [][2]string{{"Theobromine rests on", samples(f.Theobromine)}, {"In 100 g", ends(f.Theobromine)}, {"Caffeine rests on", samples(f.Caffeine)}, {"In 100 g ", ends(f.Caffeine)}}}
	return b.worked(worked{
		title: "Theobromine and caffeine", credit: compendium.OnTheTablet + " Amount = figure for 100 g × your piece ÷ 100. " + termed(f.Table) + ".", share: 1.2, set: append(food, facts), drawn: drawn,
		says: []leaves.Block{says("A strip runs from the least to the most that the table gives; a diamond is its figure. Your own bar may lie outside it."), says("This works out what is in a piece. It says nothing of how much to eat.")},
		see:  []told.Ref{"page/theobromine", "page/differ"}, foot: []leaves.Button{way("Choose a food", Laboratory, pieceView, ""), again(pieceDial, portionDial)},
	})
}

// inPiece are the two amounts on one scale, each with the least and the most where the table gives them.
func inPiece(f measured.Food, grams float64) leaves.Drawing {
	const foot, head, px, tick, deep, least = 50, 60, 40, 32, 60, 6
	return func(r leaves.Room) (out []leaves.Mark) {
		all := []struct {
			name string
			of   *measured.Value
			fill leaves.Fill
		}{{"Theobromine", f.Theobromine, leaves.Fill{Hue: leaves.Orange}}, {"Caffeine", f.Caffeine, leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}}}
		most := 0.0
		for _, v := range all {
			most = max(most, v.of.Value)
			if v.of.Most != nil {
				most = max(most, *v.of.Most)
			}
		}
		top, parts := leaves.Nice(measured.Within(most, grams))
		at := func(per float64) float64 { return measured.Within(per, grams) / top * (r.W - 60) }
		for i, v := range all {
			y, base := r.H/2*float64(i), r.H/2*float64(i+1)-foot
			out = append(out, leaves.Text{Words: v.name, Y: y + px, Px: px, Looks: leaves.Bold})
			for n, t := range leaves.Ticks(top, parts) {
				x, anchor := t/top*(r.W-60), leaves.Middle
				if n == 0 {
					anchor = leaves.Start
				}
				out = append(out, leaves.Line(x, y+head, x, base, 2, leaves.Grey), leaves.Text{Words: leaves.Num(t), X: x, Y: base + 38, Px: tick, Anchor: anchor})
			}
			middle := (y + head + base) / 2
			if v.of.Least != nil && v.of.Most != nil {
				out = append(out, leaves.Box(at(*v.of.Least), middle-deep/2, max(at(*v.of.Most)-at(*v.of.Least), least), deep, v.fill, 4))
			}
			out = append(out, leaves.Dot(at(v.of.Value), middle, leaves.Diamond, leaves.White, 24)...)
		}
		return out
	}
}

// pieces is the foods to choose from.
func (b *Book) pieces(from int, d leaves.Reckoner) leaves.Leaf {
	l := compendium.List{Title: "Choose a food", Kind: compendium.Measured, Credit: termed(drugTables...) + ".", Middle: way("In a piece", Laboratory, amountView, ""), Wide: 14}
	for i, f := range b.offeredFoods() {
		name := f.Food
		if i == d.At(pieceDial) {
			name += " (showing)"
		}
		l.Rows = append(l.Rows, leaves.Item{Name: name, End: f.Table, Act: leaves.To(leaves.At(Laboratory, amountView, ""), leaves.Preset{Dial: pieceDial, To: i})})
	}
	return l.Leaf(from)
}
