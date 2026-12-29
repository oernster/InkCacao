package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkcacao/internal/domain/lands"
)

// family is one of the eight sectors of the wheel with its three words. The list is the app's own.
type family struct {
	name  string
	words []string
}

var families = []family{
	{"Fruity", []string{"citrus", "berry", "dried fruit"}}, {"Floral", []string{"rose", "jasmine", "blossom"}}, {"Nutty", []string{"almond", "hazelnut", "walnut"}}, {"Roasted", []string{"coffee", "toast", "smoke"}},
	{"Caramel", []string{"honey", "toffee", "malt"}}, {"Earthy", []string{"mushroom", "hay", "soil"}}, {"Spicy", []string{"pepper", "cinnamon", "liquorice"}}, {"Woody", []string{"oak", "cedar", "tobacco"}},
}

// wheel is the families in a round, each filled from the middle by how many of its words were chosen. Those
// that have some are named in bold with their number.
func wheel(chosen []string, px int) leaves.Drawing {
	const (
		names, over, away, down = 420, 130, 18, 13
		rings, steps, upright   = 3, 10, .2
		edge                    = 3
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		cx, cy := r.W/2, r.H/2
		radius, sector := min((r.W-names)/2, (r.H-over)/2), 2*math.Pi/float64(len(families))
		for i, f := range families {
			from, n := sector*(float64(i)-.5)-math.Pi/2, 0
			for _, w := range f.words {
				if slices.Contains(chosen, w) {
					n++
				}
			}
			for ring := rings; ring > 0; ring-- {
				q, fill := radius*float64(ring)/rings, leaves.Fill{Hue: leaves.White}
				if ring <= n {
					fill.Hue = leaves.Orange
				}
				at := [][2]float64{{cx, cy}}
				for s := range steps + 1 {
					sin, cos := math.Sincos(from + sector*float64(s)/steps)
					at = append(at, [2]float64{cx + q*cos, cy + q*sin})
				}
				out = append(out, leaves.Poly{At: at, Fill: &fill, Edge: edge})
			}
			sin, cos := math.Sincos(from + sector/2)
			name := leaves.Text{Words: f.name, X: cx + (radius+away)*cos, Y: cy + (radius+away+away)*sin + down, Px: px, Anchor: leaves.Middle}
			if n > 0 {
				name.Words, name.Looks = f.name+" "+figure(n), leaves.Bold
			}
			if cos > upright {
				name.Anchor = leaves.Start
			} else if cos < -upright {
				name.Anchor = leaves.End
			}
			out = append(out, name)
		}
		return out
	}
}

// seen is a button to a page of an entry.
func (b *Book) seen(label string, e record.Entry, view string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, e.No, ""))}
}

// grownIn is the country that a tasting says its cacao is from; nil where it is none that the app tells of.
func (b *Book) grownIn(e record.Entry) *lands.Land {
	for _, r := range b.growers() {
		if r.Land.Name == e.Facts[origin] {
			return r.Land
		}
	}
	return nil
}

// tasting is the page of one: what the chocolate is (FR-090).
func (b *Book) tasting(e record.Entry) leaves.Leaf {
	const most, wheelPx = 300, 34
	sort := b.mine.SortOf(MyTasting)
	foot := []leaves.Button{b.seen("How it tasted", e, tastedView)}
	if of := b.grownIn(e); of != nil {
		foot = append(foot, way("About "+of.Name, World, countryView, of.Code))
	}
	first := leaves.Block(b.mine.Pen(e, itsName, 0, most))
	if stands := b.covers(e); stands != "" {
		first = leaves.Name{Name: stands, Under: "its name is covered"}
	}
	left := []leaves.Block{first, b.mine.Pen(e, sort.Some(maker)[0], 0, most), b.mine.Rating(e)}
	words := "No words chosen yet."
	if marked(e) {
		words = leaves.Joined(e.Marks)
	}
	right := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Rows: b.mine.Asked(e, sort.Some(ofKind, origin, cocoa, lot, on)...)}, bar("Tasted of", ""), says(words)}
	ways := []leaves.Button{b.seen("Choose taste words", e, marksView)}
	if of, blind := b.blindOf(e); blind {
		right = append(right, says("Tasted blind, as number "+e.Facts[number]+"."))
		ways = append(ways, b.seen("The blind tasting", of, MyBlind))
	}
	see := leaves.See{Ways: ways}
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: flat(right, []leaves.Block{leaves.Draw{What: wheel(e.Marks, wheelPx), Low: 230, Weight: 3}, see})}}
	out.Tall = flat(left, right, []leaves.Block{see})
	return out
}

// tasted is what the reader wrote of how it tasted, a box for each sense. Its arrows go to the same page of
// the tastings beside it.
func (b *Book) tasted(e record.Entry) leaves.Leaf {
	const low, most = 170, 420
	pens := make([]leaves.Block, len(senses))
	for i, f := range senses {
		pens[i] = b.mine.Pen(e, f, low, most)
	}
	half := len(pens) / 2
	out := b.mine.Of(e, "How it tasted", append([]leaves.Button{b.seen("Its facts", e, MyTasting), b.seen("Taste words", e, marksView)}, b.mine.Deleting(e)...)...)
	out.Before.Link.View, out.After.Link.View = tastedView, tastedView
	out.Credit = b.mine.Dated(e) + ". " + diary.Stays
	return beside(out, 1, pens[:half:half], pens[half:])
}

// tasteWords is the page the words for its taste are chosen on.
func (b *Book) tasteWords(e record.Entry) leaves.Leaf {
	const first, low, most, wheelPx = 220, 74, 112, 38
	here := b.mine.Link(marksView, e.No, "")
	var rows []leaves.Block
	for _, f := range families {
		of := leaves.Choices{Across: len(f.words), Family: f.name, First: first, Low: low, Most: most}
		for _, w := range f.words {
			of.Of = append(of.Of, leaves.Button{Label: w, On: slices.Contains(e.Marks, w), Act: leaves.Write(func() leaves.Link { return b.mine.Change(e.Marked(w), here) })})
		}
		rows = append(rows, of)
	}
	var foot []leaves.Button
	if marked(e) {
		foot = append(foot, leaves.Button{Label: "Clear them all", Act: leaves.Write(func() leaves.Link {
			none := e
			none.Marks = nil
			return b.mine.Change(none, here)
		})})
	}
	out := b.mine.Leaf("Taste words", "InkCacao's own list, no standard. Words of your own go under Taste, by hand.", leaves.Button{}, append(foot, b.seen("Done", e, MyTasting))...)
	return beside(out, 1.35, rows, []leaves.Block{leaves.Draw{What: wheel(e.Marks, wheelPx), Low: 560, Weight: 3}, says("Tap a word to choose it; tap it again to take it back."), says("The wheel fills outwards: one ring for each word chosen of the three.")})
}
