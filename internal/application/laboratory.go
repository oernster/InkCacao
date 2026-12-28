package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/mixed"
)

// The views of the experiments that are this app's own.
const (
	percentView = "percentage"
	ganacheView = "ganache"
	amountView  = "amount"
	pieceView   = "piece" // the foods to choose a piece of
)

// The dials of those experiments.
const (
	massDial     = "percent.mass"
	butterDial   = "percent.butter"
	powderDial   = "percent.powder"
	sugarDial    = "percent.sugar"
	milkDial     = "percent.milk"
	ratioDial    = "ganache.ratio"
	wholeDial    = "ganache.whole"
	darkDial     = "ganache.chocolate"
	creamDial    = "ganache.cream"
	ganacheDial  = "ganache.by"
	pieceDial    = "amount.food"
	portionDial  = "amount.grams"
	mostMass     = 10_000
	mostPortion  = 500
	mostRatio    = 4
	tenth        = 10 // the steps of a dial that goes by tenths
	firstPortion = 25
)

// What a ganache is set by.
const (
	byWhole = iota
	byChocolate
	byCream
)

// ownRack is the dials of the app's own experiments, within the limits of FR-081.
func (b *Book) ownRack(r dials.Rack) {
	grams := func(least, first int) dials.Dial {
		return dials.Dial{Least: least, First: first, Most: mostMass, Per: 1, Taps: compendium.ByWeight}
	}
	r[massDial], r[butterDial], r[powderDial], r[sugarDial], r[milkDial] = grams(0, 600), grams(0, 100), grams(0, 0), grams(0, 300), grams(0, 0)
	r[ratioDial] = dials.Dial{Least: tenth, First: 2 * tenth, Most: mostRatio * tenth, Per: tenth, Taps: [][2]int{{mostRatio * tenth, 1}}}
	r[wholeDial], r[darkDial], r[creamDial] = grams(1, 450), grams(1, 300), grams(1, 150)
	r[ganacheDial] = upTo(byCream)
	r[pieceDial] = upTo(len(b.offeredFoods()) - 1)
	r[portionDial] = dials.Dial{Least: 1, First: firstPortion, Most: mostPortion, Per: 1, Taps: [][2]int{{mostPortion, 5}}}
}

// ownSettled turns the other masses of a ganache to the one that was turned, so that each way to set it starts
// from the same ganache.
func ownSettled(r dials.Rack, s dials.Set, turned string) dials.Set {
	var g mixed.Ganache
	parts := r.In(s, ratioDial)
	by := r.At(s, ganacheDial)
	switch {
	case turned == wholeDial, turned == ratioDial && by == byWhole:
		g = mixed.Whole(parts, r.In(s, wholeDial))
	case turned == darkDial, turned == ratioDial && by == byChocolate:
		g = mixed.WithChocolate(parts, r.In(s, darkDial))
	case turned == creamDial, turned == ratioDial:
		g = mixed.WithCream(parts, r.In(s, creamDial))
	default:
		return s
	}
	for _, d := range []struct {
		name string
		to   float64
	}{{wholeDial, g.All()}, {darkDial, g.Chocolate}, {creamDial, g.Cream}} {
		if d.name != turned {
			s = r.With(s, d.name, r[d.name].Of(d.to))
		}
	}
	return s
}

// laboratory is the experiments that every kitchen has, as this app starts them (FR-082, FR-083, FR-087).
func (b *Book) laboratory() *compendium.Laboratory {
	fridge := leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}
	l := &compendium.Laboratory{
		Pages: b.pages, Subject: Laboratory, Foods: termed(usda) + ".", Want: 750,
		Scale: []compendium.Start{{Food: "dark70", Grams: 200}, {Food: cream, Grams: 100}}, Mixed: []compendium.Start{{Food: "dark60", Grams: 300}, {Food: "milk", Grams: 100}},
		Marks: []compendium.Mark{{From: 45, To: 50, Words: "melt dark", Fill: leaves.Fill{Hue: leaves.Red}}, {From: 31, To: 32, Words: "work dark", Fill: leaves.Fill{Hue: leaves.Orange}}, {From: 28, To: 29, Words: "cool dark", Fill: waterFill}, {From: 0, To: 5, Words: "a fridge", Fill: fridge}},
		Cold:  0, Hot: 60, Each: 10, Warm: 45, MarksCredit: "Marks: Kumbár and others, 2021, CC BY 4.0; Food Standards Agency, OGL v3.0.",
		Under: map[string]compendium.Around{
			compendium.ScalerView: {Says: []string{"Amounts grow evenly. Time and temperature do not grow with them; nor do tins."}, See: []told.Ref{"sweet/ganache", "page/recipes"}},
			compendium.TimesView:  {Says: []string{"A recipe in cups stays in cups. What a cup of cocoa weighs depends on how it is filled, so it is never turned into grams here."}, See: []told.Ref{"product/powder", "page/recipes"}},
			compendium.MixView:    {Says: []string{"The figures are of one food table; your own bar may differ. This foretells no texture."}, See: []told.Ref{"page/inside", "page/percentage"}},
			compendium.WarmthView: {Says: []string{"The marks are dark chocolate of 55.5% in one paper and the fridge of the Food Standards Agency."}, See: []told.Ref{"page/tempering", "page/crystals", "tool/infrared"}},
		},
	}
	for _, f := range b.Almanac.Foods.All() {
		if f.Table == b.Almanac.Foods.All()[0].Table {
			l.Offered = append(l.Offered, b.Almanac.Foods.One(f.ID))
		}
	}
	for _, p := range parts {
		l.Parts = append(l.Parts, compendium.Shown{Holds: p.holds, Name: capital(p.words), Fill: p.fill})
	}
	return l
}

const usda = "USDA, FoodData Central, SR Legacy"

// experiments are the six, which the subject opens on (FR-080).
func (b *Book) experiments(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.sixExperiments(), true
	case percentView:
		return b.percentage(d), true
	case ganacheView:
		return b.ganache(d), true
	case amountView:
		return b.amount(d), true
	case pieceView:
		return b.pieces(at.From, d), true
	}
	return b.lab.Leaf(at, d)
}

func (b *Book) sixExperiments() leaves.Leaf {
	cards := leaves.Grid{Low: 260, Px: 42}
	share := func(of float64, fill leaves.Fill) compendium.Share { return compendium.Share{Of: of, Fill: fill} }
	for _, e := range []struct {
		name, under, view string
		draw              leaves.Drawing
	}{
		{"Recipe scaler", "more or less of a recipe", compendium.ScalerView, compendium.Scales},
		{"Make-up of a mix", "fat, sugar and the rest", compendium.MixView, compendium.Stack(share(35, butterFill), share(45, sugarFill), share(20, leaves.Fill{Hue: leaves.Red, Pattern: "level"}))},
		{"Cocoa percentage", "from what goes in", percentView, compendium.Stack(share(70, black), share(30, sugarFill))}, {"Ganache", "chocolate to cream", ganacheView, compendium.Stack(share(67, chocoFill), share(33, white))},
		{"Theobromine and caffeine", "in a piece you weigh", amountView, b.shape("theobromine")}, {"Temperature", "Celsius, Fahrenheit, kelvin", compendium.WarmthView, compendium.Thermometer},
	} {
		cards.Cards = append(cards.Cards, leaves.Card{Name: e.name, Under: []string{e.under}, Draw: e.draw, Act: leaves.To(leaves.At(Laboratory, e.view, ""))})
	}
	wide, tall := cards, cards
	wide.Across, tall.Across = 3, 2
	return leaves.Leaf{
		Title: "Laboratory", Kind: compendium.WorkedOut, Credit: "Every experiment works out arithmetic from figures you set. None says what is good or how much to eat.",
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{wide}}}, Tall: []leaves.Block{tall}, Foot: []leaves.Button{way("A recipe, more or less", Laboratory, compendium.TimesView, "")},
	}
}
