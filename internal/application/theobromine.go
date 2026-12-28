package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkcacao/internal/domain/measured"
)

// The views of Theobromine.
const (
	foodView       = "food"
	figuresOfView  = "figures"
	differView     = "differ"
	barsView       = "bars"
	alkaloidsView  = "studies"
	brazilBars     = "PMC12988597"
	americanTable  = "USDA SR Legacy"
	seventy        = "Chocolate, dark, 70-85% cacao solids"
	alkaloidPrefix = "alkaloids-"
)

// notGiven stands for what a source does not give (FR-005, FR-062).
const notGiven = "not given"

// noAdvice is on the pages of what a food holds of the two (FR-088).
const noAdvice = "These pages tell what was measured in foods. They say nothing of how much to eat."

func (b *Book) theobromine(at leaves.Link, _ leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.twoMolecules(), true
	case figuresOfView:
		return b.figureList(at.From), true
	case foodView:
		return b.food(at.ID)
	case differView:
		return b.differ(), true
	case barsView:
		return b.bars(), true
	case alkaloidsView:
		return b.alkaloids(), true
	}
	return leaves.Leaf{}, false
}

// twoMolecules is the page Theobromine opens on: the two side by side, the methyl group that one has more ringed
// (FR-060).
func (b *Book) twoMolecules() leaves.Leaf {
	one := func(id string, ringed ...int) []leaves.Block {
		t, m := b.one(molecule, id), b.atomsOf(id)
		facts := leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}
		if mass := factOf(t, "Molar mass"); mass != "" {
			facts.Rows = append(facts.Rows, [2]string{"Molar mass", mass})
		}
		return []leaves.Block{bar(t.Name, ""), leaves.Draw{What: b.shape(id, ringed...), Low: 340, Weight: 1}, facts}
	}
	two := []leaves.Block{
		leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: one("theobromine")}, {Share: 1, Blocks: one("caffeine", extraMethyl(b.atomsOf("caffeine")))}}},
		says("Caffeine holds one methyl group more, ringed in the drawing: three where theobromine holds two."), atoms(4, "C", "N", "O", "H"),
	}
	words := flat([]leaves.Block{leaves.Name{Name: "The tree's own bitter"}, leaves.Say{Words: b.words(part, "theobromine", 0)}, says(noAdvice)}, b.pages.See("See also", "page/differ", "principle/bitterness", "molecule/theobromine", "molecule/caffeine"))
	return beside(leaves.Leaf{
		Title: "Theobromine", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ". Words: " + compendium.Tellers(b.one(part, "theobromine").Words) + ".",
		Foot: []leaves.Button{way("Figures by food", Theobromine, figuresOfView, ""), way("Studies", Theobromine, alkaloidsView, ""), way("In a piece", Laboratory, amountView, "")},
	}, 1.5, two, words)
}

// milligrams is a value as a page writes it; nil is not given.
func milligrams(v *measured.Value) string {
	if v == nil {
		return notGiven
	}
	return leaves.Exact(v.Value) + " mg"
}

// figureList is every food with a figure, table by table.
func (b *Book) figureList(from int) leaves.Leaf {
	const wide, tall = 9, 13
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(b.Figures), each, from)
		table := leaves.Table{Heads: []string{"Food, 100 g", "Table", "Theobromine", "Caffeine"}, Shares: []float64{3, 1.4, 1, .8}, Px: 34, Low: 66, Most: 90}
		for _, f := range b.Figures[of.From:of.To] {
			table.Rows = append(table.Rows, []string{f.Food, f.Table, milligrams(f.Theobromine), milligrams(f.Caffeine)})
			table.Acts = append(table.Acts, leaves.To(leaves.At(Theobromine, foodView, f.ID)))
		}
		return []leaves.Block{table, says("The tables were made in different ways; a row is not to be weighed against another table's. " + notYours)}
	}
	return leaves.Leaf{
		Title: "Figures by food", Kind: compendium.Measured, Credit: termed(drugTables...) + ".", Middle: back(Theobromine), Listing: leaves.Listing{Rows: len(b.Figures), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall), Foot: []leaves.Button{way("Why do the tables differ?", Theobromine, differView, "")},
	}
}

// figured is a food by its ID; nil for none.
func (b *Book) figured(id string) *measured.Food {
	if i := slices.IndexFunc(b.Figures, func(f measured.Food) bool { return f.ID == id }); i >= 0 {
		return &b.Figures[i]
	}
	return nil
}

func samples(v *measured.Value) string {
	switch {
	case v.Samples == 0:
		return notGiven
	case v.Samples == 1:
		return "1 sample"
	}
	return count(v.Samples, "samples")
}

func ends(v *measured.Value) string {
	if v.Least == nil || v.Most == nil {
		return notGiven
	}
	if *v.Least == *v.Most {
		return leaves.Exact(*v.Least) + " mg"
	}
	return leaves.Exact(*v.Least) + " to " + leaves.Exact(*v.Most) + " mg"
}

// valued is all that a table says of a value (FR-062).
func valued(name string, v *measured.Value) []leaves.Block {
	if v == nil {
		return []leaves.Block{bar(name, ""), leaves.Facts{Rows: [][2]string{{"In 100 g", notGiven}}}}
	}
	return []leaves.Block{bar(name, ""), leaves.Facts{Rows: [][2]string{{"In 100 g", milligrams(v)}, {"How", cmp.Or(v.How, notGiven)}, {"Rests on", samples(v)}, {"Least and most", ends(v)}}}}
}

// food is the page of one with both of its values.
func (b *Book) food(id string) (leaves.Leaf, bool) {
	f := b.figured(id)
	if f == nil {
		return leaves.Leaf{}, false
	}
	i := slices.IndexFunc(b.Figures, func(o measured.Food) bool { return o.ID == id })
	n := len(b.Figures)
	at := func(i int) leaves.Act { return leaves.To(leaves.At(Theobromine, foodView, b.Figures[(i+n)%n].ID)) }
	out := both(leaves.Leaf{
		Title: "One food", Called: f.Food, Kind: compendium.Measured, Credit: termed(f.Table) + ".", Middle: way("Figures by food", Theobromine, figuresOfView, ""), Arrows: true, Before: at(i - 1), After: at(i + 1),
	}, leaves.Name{Name: f.Food, Under: f.Table}, pair(1, valued("Theobromine", f.Theobromine), valued("Caffeine", f.Caffeine)), says(notYours+" "+noAdvice))
	if f.Theobromine != nil && f.Caffeine != nil {
		if k := slices.IndexFunc(b.offeredFoods(), func(o measured.Food) bool { return o.ID == id }); k >= 0 {
			out.Foot = []leaves.Button{{Label: "In a piece", Act: leaves.To(leaves.At(Laboratory, amountView, ""), leaves.Preset{Dial: pieceDial, To: k})}}
		}
	}
	return out, true
}

// foodEntries are the foods with a figure, for Find.
func (b *Book) foodEntries() (out []leaves.Entry) {
	for _, f := range b.Figures {
		out = append(out, leaves.Entry{Name: f.Food, Under: f.Table, Link: leaves.At(Theobromine, foodView, f.ID)})
	}
	return out
}

// powders are the cocoa powders of the tables that made their own figure, for the chart of how they differ.
var powders = []struct{ id, name string }{
	{"usda-sr-legacy-169593", "USDA, unsweetened"}, {"usda-sr-legacy-169594", "USDA, with alkali"}, {"usda-sr-legacy-170657", "USDA, alkali, more fat"}, {"australia-afcd-3-f002980", "Australia"}, {"frida-6-1-1256", "Denmark"},
}

// differ is one kind of food in three tables, source by source (FR-061).
func (b *Book) differ() leaves.Leaf {
	const top = 400
	var rows []across
	for _, p := range powders {
		v := b.figured(p.id).Caffeine
		rows = append(rows, across{name: p.name, said: leaves.Exact(v.Value) + ", " + v.How, value: v.Value})
	}
	left := []leaves.Block{bar("Caffeine in cocoa powder", "mg in 100 g"), barred{left: 440, right: 400, top: top, fill: leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}, low: 90, most: 150, weight: 1}.of(rows)}
	i := slices.IndexFunc(b.Figures, func(f measured.Food) bool { return f.Food == seventy && f.Table == americanTable })
	dark := b.Figures[i].Theobromine
	right := flat([]leaves.Block{
		leaves.Name{Name: "Cocoa powder"}, says("Three food tables, one kind of food, five answers. The foods of the American table differ by alkali and by fat; the others do not say."),
		says("Canada's table gives the same figures as the American one because it copied them, so it is not counted again."), bar("How sure is a figure?", ""),
		leaves.Facts{Rows: [][2]string{{"Dark, 70 to 85%", milligrams(dark)}, {"Rests on", samples(dark)}, {"Least and most", ends(dark)}}}, says("Theobromine in 100 g, from the American table. " + notYours),
	}, b.pages.See("See also", "page/theobromine", "page/study", "step/s-alkali"))
	return beside(leaves.Leaf{
		Title: "Why do the tables differ?", Kind: compendium.Measured, Credit: "USDA SR Legacy, public domain. AFCD 3 and Frida 6.1, CC BY 4.0.", Middle: back(Theobromine),
		Foot: []leaves.Button{way("All the figures", Theobromine, figuresOfView, "")},
	}, 1.4, left, right)
}

// bars is one study of 45 bars, each strip from the least to the most (FR-061).
func (b *Book) bars() leaves.Leaf {
	chart := func(of func(measured.Bars) measured.Spread, top float64, ticks int, fill leaves.Fill) leaves.Block {
		return leaves.Draw{Low: 260, Most: 420, Weight: 1, What: spreads(b.Sets.Bars, of, top, ticks, fill)}
	}
	left := []leaves.Block{
		bar("Theobromine, grams in a kilogram of chocolate", ""), chart(func(o measured.Bars) measured.Spread { return o.Theobromine }, 25, 5, leaves.Fill{Hue: leaves.Orange}),
		bar("Caffeine, grams in a kilogram of chocolate", ""), chart(func(o measured.Bars) measured.Spread { return o.Caffeine }, 2, 2, leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}),
	}
	right := flat([]leaves.Block{
		leaves.Name{Name: "One study", Under: "bars grouped by cocoa percentage"}, says("Forty-five craft bars from one state of Brazil, measured one by one. The strip runs from the least to the most; the diamond is the mean."),
		says("Two bars of the same group can differ several times over. A percentage tells how much came from the bean, not how much of this is in it."), says(notYours),
	}, b.pages.See("See also", "page/theobromine", "page/differ", "principle/percentage"))
	return beside(leaves.Leaf{
		Title: "Forty-five bars, measured", Kind: compendium.Measured, Credit: b.paper(brazilBars) + ", " + b.licence(brazilBars) + ": craft bars of Espírito Santo, Brazil.", Middle: way("Studies", Theobromine, alkaloidsView, ""),
		Foot: []leaves.Button{way("The study", Science, studyView, brazilBars)},
	}, 1.5, left, right)
}

// spreads are strips from the least to the most of each group with a diamond at the mean.
func spreads(of []measured.Bars, get func(measured.Bars) measured.Spread, top float64, parts int, fill leaves.Fill) leaves.Drawing {
	const left, right, foot, deep, px = 390, 40, 50, 44, 36
	return func(r leaves.Room) (out []leaves.Mark) {
		base := r.H - foot
		at := func(v float64) float64 { return left + v/top*(r.W-left-right) }
		for _, v := range leaves.Ticks(top, parts) {
			out = append(out, leaves.Line(at(v), 0, at(v), base, 2, leaves.Grey), leaves.Text{Words: leaves.Num(v), X: at(v), Y: base + 38, Px: 32, Anchor: leaves.Middle})
		}
		each := base / float64(len(of))
		for i, o := range of {
			s, y := get(o), each*(float64(i)+.5)+12
			out = append(out, leaves.Text{Words: o.Name, Y: y + 12, Px: px, Looks: leaves.Bold, Room: left - 10, Least: 30}, leaves.Box(at(s.Low), y-deep/2, at(s.High)-at(s.Low), deep, fill, 4))
			out = append(append(out, leaves.Dot(at(s.Mean), y, leaves.Diamond, leaves.White, 24)...), leaves.Text{Words: leaves.Exact(s.Mean), X: at(s.Mean), Y: y - 36, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true})
		}
		return out
	}
}

// alkaloids are the papers that measured the two, each on its own page: none is mixed with another.
func (b *Book) alkaloids() leaves.Leaf {
	rows := leaves.Items{Low: 90, Most: 130, Rows: []leaves.Item{{Name: "Forty-five bars, measured", Under: b.paper(brazilBars), Act: leaves.To(leaves.At(Theobromine, barsView, ""))}}}
	for _, t := range b.Tables {
		if strings.HasPrefix(t.ID, alkaloidPrefix) {
			rows.Rows = append(rows.Rows, leaves.Item{Name: t.Name, Under: b.paper(t.Study), Act: leaves.To(leaves.At(Science, tableView, t.ID))})
		}
	}
	return both(leaves.Leaf{Title: "Studies of theobromine", Kind: compendium.Measured, Credit: "Each paper with its own terms, named on its page.", Middle: back(Theobromine)}, rows,
		says("Some give milligrams in a gram, some per cent, some of beans with their fat taken out. That is why each stands on its own. "+notYours))
}
