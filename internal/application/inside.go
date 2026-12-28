package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
)

// tableDial is the food table whose foods are shown side by side.
const tableDial = "inside.table"

// How many foods stand on a page of each layout.
const (
	insideWide = 4
	insideTall = 5
)

const hundred = 100

// parts are what the bars of a food are made of, in their order.
var parts = []struct {
	holds, words string
	fill         leaves.Fill
}{
	{"fat", "fat", butterFill}, {"sugars", "sugars", sugarFill}, {"fibre", "fibre", leaves.Fill{Hue: leaves.Green, Pattern: "grid"}}, {"protein", "protein", leaves.Fill{Hue: leaves.Red, Pattern: "level"}}, {"water", "water", waterFill},
}

func (b *Book) insideRack(r dials.Rack) {
	r[tableDial] = upTo(len(b.foodTableNames()) - 1)
	w := upTo(len(words) - 1)
	w.First = milkWord
	r[wordDial] = w
}

// foodTableNames are the food tables in the order of the data, which begins with the American one.
func (b *Book) foodTableNames() (out []string) {
	seen := map[string]bool{}
	for _, f := range b.Almanac.Foods.All() {
		if !seen[f.Table] {
			seen[f.Table] = true
			out = append(out, f.Table)
		}
	}
	return out
}

// shownFirst are the foods that the page opens with.
var shownFirst = []string{"dark70", "dark60", "milk", "white"}

// cream is a food of the laboratory alone: a ganache needs it but it is no chocolate.
const cream = "cream"

// foodsOf are the chocolate foods of a table; those of the first page of the American one stand first.
func (b *Book) foodsOf(table string) []*almanac.Food {
	first := map[string]bool{}
	out := b.pages.Foods(shownFirst...)
	if out[0].Table != table {
		out = nil
	}
	for _, f := range out {
		first[f.ID] = true
	}
	return append(out, b.Almanac.Foods.Where(func(f *almanac.Food) bool { return f.Table == table && !first[f.ID] && f.ID != cream })...)
}

// inside is what 100 g of some foods of one table hold, a bar for each (FR-045).
func (b *Book) inside(from int, d leaves.Reckoner) leaves.Leaf {
	table := b.foodTableNames()[d.At(tableDial)]
	foods := b.foodsOf(table)
	bars := func(each int) []leaves.Block {
		of := leaves.PartOf(len(foods), each, from)
		return []leaves.Block{bar("In 100 g, foods of one food table", ""), leaves.Draw{What: holding(foods[of.From:of.To]), Low: 780, Weight: 1}}
	}
	key := func(across int) leaves.Key {
		out := leaves.Key{Across: across}
		for _, p := range parts {
			out.Rows = append(out.Rows, leaves.Keyed{Fill: p.fill, Words: p.words})
		}
		return leaves.Key{Across: across, Rows: append(out.Rows, leaves.Keyed{Fill: white, Words: "the rest or not given"})}
	}
	var over []leaves.Block
	if slices.ContainsFunc(foods, func(f *almanac.Food) bool { return summed(f) > hundred }) {
		over = []leaves.Block{says("The parts of some foods add up to a little over 100 g.")}
	}
	told := flat(over, []leaves.Block{
		says("A cocoa percentage alone tells neither sweetness nor quality: two bars of 70% may hold different shares of butter."),
		says("Foods of two tables never stand side by side here: they were measured in different ways. " + notYours),
	}, b.pages.See("See also", "page/percentage", "page/mix", "principle/percentage"))
	return leaves.Leaf{
		Title: "What is in it", Kind: compendium.Measured, Credit: termed(table) + ". Each bar is 100 g of the food.", Middle: back(Chocolate), Listing: leaves.Listing{Rows: len(foods), Wide: insideWide, Tall: insideTall},
		Wide: []leaves.Column{{Share: 1.9, Blocks: bars(insideWide)}, {Share: 1, Blocks: append([]leaves.Block{key(1)}, told...)}}, Tall: flat(bars(insideTall), []leaves.Block{key(2)}, told),
		Foot: []leaves.Button{way("Choose a food", Chocolate, foodsView, ""), way("Theobromine", Theobromine, "", ""), way("Another food table", Chocolate, tablesView, "")},
	}
}

// summed is what the parts of a food make in 100 g as its table prints them.
func summed(f *almanac.Food) (all float64) {
	for _, p := range parts {
		all += f.Holds[p.holds]
	}
	return all
}

// holding is a bar for each food, its parts side by side; what the table does not give is said beside its name.
func holding(of []*almanac.Food) leaves.Drawing {
	const head, foot, name, deepest, edge, px, least, inner, drop, title = 50, 30, 38, 130, 4, 34, 100, 44, 12, 38
	return func(r leaves.Room) (out []leaves.Mark) {
		each, whole := r.H/float64(len(of)), float64(hundred)
		for _, f := range of {
			whole = max(whole, summed(f))
		}
		for i, f := range of {
			y, deep, x := each*float64(i)+head, min(each-head-foot, deepest), 0.0
			var missing []string
			box := func(v float64, fill leaves.Fill) {
				wide := r.W * v / whole
				out = append(out, leaves.Box(x, y, wide, deep, fill, edge))
				if wide > least {
					middle := x + wide/2
					out = append(out, leaves.Box(middle-inner, y+deep/2-px*.75, 2*inner, px*1.4, white, 0), leaves.Text{Words: leaves.Digits(v, 3), X: middle, Y: y + deep/2 + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Room: 2 * inner, Least: 30})
				}
				x += wide
			}
			rest := float64(hundred)
			for _, p := range parts {
				v, given := f.Holds[p.holds]
				switch {
				case !given:
					missing = append(missing, p.words)
				case v > 0:
					box(v, p.fill)
					rest -= v
				}
			}
			if rest > 0 {
				box(rest, white)
			}
			words := f.Name
			if len(missing) > 0 {
				words += "; not given: " + leaves.Joined(missing)
			}
			out = append(out, leaves.Text{Words: words, Y: y - drop, Px: title, Looks: leaves.Bold, Room: r.W, Least: 30})
		}
		return out
	}
}

// foodList is the foods of the table that is chosen; a tap brings the bars to one.
func (b *Book) foodList(from int, d leaves.Reckoner) leaves.Leaf {
	table := b.foodTableNames()[d.At(tableDial)]
	l := compendium.List{Title: "Choose a food", Kind: compendium.Measured, Credit: termed(table) + ".", Middle: way("What is in it", Chocolate, insideView, ""), Foot: []leaves.Button{way("Another food table", Chocolate, tablesView, "")}}
	for i, f := range b.foodsOf(table) {
		to := leaves.At(Chocolate, insideView, "")
		to.From = i
		l.Rows = append(l.Rows, leaves.Item{Name: f.Name, Act: leaves.To(to)})
	}
	return l.Leaf(from)
}

func (b *Book) foodTables(d leaves.Reckoner) leaves.Leaf {
	rows := leaves.Items{Low: 100, Most: 140}
	for i, t := range b.foodTableNames() {
		name := t
		if i == d.At(tableDial) {
			name += " (showing)"
		}
		rows.Rows = append(rows.Rows, leaves.Item{Name: name, End: count(len(b.foodsOf(t)), "foods"), Act: leaves.To(leaves.At(Chocolate, insideView, ""), leaves.Preset{Dial: tableDial, To: i})})
	}
	return both(leaves.Leaf{Title: "Which food table?", Kind: compendium.Measured, Credit: "Each table with its own terms; About these figures lists them.", Middle: way("What is in it", Chocolate, insideView, "")}, rows, says("Foods of two tables never stand side by side here: they were measured in different ways."))
}
