package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// How many chocolates a blind tasting may have and how many it starts with.
const (
	fewest = 2
	most   = 6
	atOnce = 4
)

// The facts of a blind tasting: how many there are, how far it has come and which chocolate has which number.
const (
	many  = "many"
	stage = "stage"
	order = "order"
)

// How far a blind tasting has come after its names are written: its numbers are on the screen for the helper,
// then the names are covered, then they show.
const (
	numbered = "numbered"
	covered  = "covered"
	shown    = "shown"
)

// number is the number a tasting had blind; ofBlind is what it has the number of its blind tasting under.
const (
	number  = "number"
	ofBlind = "blind"
)

// chocolates are the names a blind tasting begins with.
func chocolates() (out []record.Field) {
	for i := range most {
		letter := string(rune('A' + i))
		out = append(out, record.Field{ID: strings.ToLower(letter), Name: "Chocolate " + letter})
	}
	return out
}

// howMany is the number of chocolates of a blind tasting.
func howMany(e record.Entry) int {
	n, err := strconv.Atoi(e.Facts[many])
	if err != nil {
		return atOnce
	}
	return min(max(n, fewest), most)
}

// plates are the names of a blind tasting in the order of their numbers; one with no name keeps its letter.
func plates(e record.Entry) (out []ink.Words) {
	all := chocolates()
	for _, s := range strings.Split(e.Facts[order], ",") {
		i, err := strconv.Atoi(s)
		if err != nil || i < 0 || i >= most {
			continue
		}
		name := e.Words[all[i].ID]
		if name.Empty() {
			name.Typed = all[i].Name
		}
		out = append(out, name)
	}
	return out
}

// blindOf is the blind tasting that a tasting is of; false for one that was not tasted blind.
func (b *Book) blindOf(e record.Entry) (record.Entry, bool) {
	of, has := b.mine.Numbered(e.Refs[ofBlind])
	return of, has && of.Sort == MyBlind
}

// tastingsOf are those of a blind tasting that are there still, in the order of their numbers.
func (b *Book) tastingsOf(of record.Entry) (out []record.Entry) {
	for i := range most {
		if e, has := b.mine.Numbered(of.Refs[figure(i+1)]); has {
			out = append(out, e)
		}
	}
	return out
}

// shows says that the names of a blind tasting may be seen: somebody asked or each has a rating (FR-091).
func (b *Book) shows(of record.Entry) bool {
	return of.Facts[stage] == shown || !slices.ContainsFunc(b.tastingsOf(of), func(e record.Entry) bool { return e.Rating == leaves.NoRating })
}

// covers is what stands for the name of a tasting while it is covered; empty for any other entry.
func (b *Book) covers(e record.Entry) string {
	if of, blind := b.blindOf(e); !blind || b.shows(of) {
		return ""
	}
	return "Number " + e.Facts[number]
}

// blind is the page of a blind tasting as far as it has come.
func (b *Book) blind(e record.Entry) leaves.Leaf {
	switch e.Facts[stage] {
	case "":
		return b.newBlind(e)
	case numbered:
		return b.forTheHelper(e)
	}
	return b.underNumbers(e)
}

// moves has a blind tasting go on, from the entry as it is by then.
func (b *Book) moves(no int, on func(record.Entry) record.Entry) leaves.Act {
	return leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(no)
		return b.mine.Change(on(now), b.mine.Page(now))
	})
}

// givesNumbers is a blind tasting with a number for each of its chocolates by chance.
func (b *Book) givesNumbers(e record.Entry) record.Entry {
	var of []string
	for _, i := range b.chance(howMany(e)) {
		of = append(of, figure(i))
	}
	return e.With(order, strings.Join(of, ",")).With(stage, numbered)
}

// newBlind is where the names are written down.
func (b *Book) newBlind(e record.Entry) leaves.Leaf {
	const low, high = 170, 230
	n := howMany(e)
	to := func(by int) leaves.Act {
		if n+by < fewest || n+by > most {
			return leaves.Act{}
		}
		return b.moves(e.No, func(now record.Entry) record.Entry { return now.With(many, figure(n+by)) })
	}
	dial := leaves.Settings{Rows: [][]leaves.Setting{{{Label: "Chocolates", Value: figure(n), Limits: figure(fewest) + " to " + figure(most), Less: to(-1), More: to(1)}}}}
	var pens []leaves.Block
	for _, f := range chocolates()[:n] {
		pens = append(pens, b.mine.Pen(e, f, low, high))
	}
	tell := []leaves.Block{
		says("Write the name of each, by hand or by keys; one with no name keeps its letter. InkCacao then gives each a number by chance."),
		says("Somebody else sets out the pieces, so that you never see which number is which."),
	}
	foot := append([]leaves.Button{{Label: "Leave it", Act: leaves.To(b.mine.Home())}}, b.mine.Deleting(e)...)
	out := b.mine.Leaf("New blind tasting", "", leaves.Button{}, append(foot, leaves.Button{Label: "Give them numbers", Act: b.moves(e.No, b.givesNumbers)})...)
	half := (n + 1) / 2
	out.Wide = []leaves.Column{{Share: 1, Blocks: append(pens[:half:half], dial)}, {Share: 1, Blocks: flat(pens[half:], tell)}}
	out.Tall = flat([]leaves.Block{dial}, pens, tell)
	return out
}

// forTheHelper shows which chocolate has which number to whoever sets them out.
func (b *Book) forTheHelper(e record.Entry) leaves.Leaf {
	const low, high, tall = 300, 480, 2
	of := plates(e)
	page := func(across int) []leaves.Block {
		down := (len(of) + across - 1) / across
		return []leaves.Block{
			diary.Loud("Hand the tablet to whoever is helping. Put a piece of each chocolate on the plate with its number, wrappers out of sight."),
			says("Then tap 'Cover the names' and hand the tablet back."),
			leaves.Draw{What: setOut(of, across), Low: low * down, Most: high * down, Weight: 1},
		}
	}
	out := b.mine.Leaf("For your helper only", "", leaves.Button{}, leaves.Button{Label: "Other numbers", Act: b.moves(e.No, b.givesNumbers)}, leaves.Button{Label: "Cover the names", Act: b.moves(e.No, b.cover)})
	across := len(of)
	if across > atOnce {
		across = (across + 1) / 2
	}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(max(across, 1))}}, page(tall)
	return out
}

// setOut has a plate with its number over each name.
func setOut(of []ink.Words, across int) leaves.Drawing {
	const gap, edge, foot, inside, px, least, size = 24, 4, 30, 40, 46, 30, 4
	const ring, middle, part, under = 110, .4, .32, .75 // the circle: its radius at the most, where and how large; the words
	return func(r leaves.Room) (out []leaves.Mark) {
		down := (len(of) + across - 1) / across
		wide, high := (r.W-gap*float64(across-1))/float64(across), (r.H-gap*float64(down-1))/float64(down)
		for i, name := range of {
			x, y := (wide+gap)*float64(i%across), (high+gap)*float64(i/across)
			out = append(append(out, leaves.Box(x, y, wide, high, leaves.Fill{Hue: leaves.White}, edge)), numberIn(x+wide/2, y+high*middle, min(high*part, ring), figure(i+1))...)
			if name.Typed != "" {
				out = append(out, leaves.Text{Words: name.Typed, X: x + wide/2, Y: y + high - foot, Px: px, Least: least, Looks: leaves.Bold, Anchor: leaves.Middle, Room: wide - inside, Cut: true})
			} else {
				out = append(out, leaves.Hand{Strokes: name.Strokes, X: x + inside, Y: y + high*under, W: wide - inside - inside, H: high*(1-under) - edge - edge, Most: size, Middled: true})
			}
		}
		return out
	}
}

// numberIn is a number in a circle.
func numberIn(x, y, r float64, n string) []leaves.Mark {
	const edge, down, large = 5, .42, 1.2
	return []leaves.Mark{leaves.Disc{X: x, Y: y, R: r, Fill: leaves.Fill{Hue: leaves.White}, Edge: edge}, leaves.Text{Words: n, X: x, Y: y + r*down, Px: int(r * large), Looks: leaves.Bold, Anchor: leaves.Middle}}
}

// cover makes a tasting of each chocolate, known by its number until the names show.
func (b *Book) cover(e record.Entry) record.Entry {
	for i, name := range plates(e) {
		n := figure(i + 1)
		one := b.mine.Add(record.Entry{Sort: MyTasting}.Writing(diary.Name, name).With(number, n).Linked(ofBlind, e.No))
		e = e.Linked(n, one.No)
	}
	return e.With(stage, covered)
}

// underNumbers are the tastings by their numbers, each with a box for what it tastes of. The names show once the
// last has a rating or when asked for.
func (b *Book) underNumbers(e record.Entry) leaves.Leaf {
	const low, high = 190, 290
	const said, wrote, arrow, gap = .4, .56, .04, 10 // shares of the width; between them
	of, shows := b.tastingsOf(e), b.shows(e)
	field := b.mine.SortOf(MyTasting).Some(taste)[0]
	var rows []leaves.Block
	for _, t := range of {
		rows = append(rows, leaves.Split{Weight: 1, Gap: gap, Parts: []leaves.Column{
			{Share: said, Blocks: []leaves.Block{leaves.Draw{What: b.under(t, shows), Low: low, Most: high, Weight: 1}}},
			{Share: wrote, Blocks: []leaves.Block{b.mine.Bare(t, field, low, high)}},
			{Share: arrow, Blocks: []leaves.Block{leaves.Draw{What: opens(b.mine.Opens(t)), Low: low, Most: high, Weight: 1}}},
		}})
	}
	title, foot := "Blind tasting", []leaves.Button{{Label: "Show the names", Act: b.moves(e.No, func(now record.Entry) record.Entry { return now.With(stage, shown) })}}
	tell := []leaves.Block{says("Write what you taste in the box; the arrow opens the same page as any tasting. The names show once the last one has a rating or when you ask.")}
	if shows {
		title, foot = "The names", []leaves.Button{{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyTasting, ""))}, {Label: "Taste them again", Act: leaves.Write(func() leaves.Link {
			return b.mine.Page(b.mine.Add(record.Entry{Sort: MyBlind, Words: e.Words}.With(many, figure(howMany(e)))))
		})}}
		tell = []leaves.Block{says("Each is now a tasting of its own as well, marked as tasted blind."), says("One tasting by one person says how it was that day, no more.")}
	}
	if len(of) == 0 {
		tell = []leaves.Block{says("None of its tastings is here any more.")}
	}
	return both(b.mine.Leaf(title, "", leaves.Button{}, append(foot, b.mine.Deleting(e)...)...), append(rows, tell...)...)
}

// under is a tasting by its number: its name where that shows and its rating.
func (b *Book) under(t record.Entry, shows bool) leaves.Drawing {
	const (
		at, radius, left, apart  = 70, 58, 160, 14
		up, down, below          = 14, 34, 44
		namePx, coverPx, notPx   = 46, 40, 36
		disc, step, hand, letter = 20, 50, 56, 3
		least                    = 30
	)
	return func(r leaves.Room) []leaves.Mark {
		mid, room := r.H/2, r.W-left-apart
		out := numberIn(at, mid, radius, t.Facts[number])
		switch name := b.mine.Head(t); {
		case !shows:
			out = append(out, leaves.Text{Words: "name covered", X: left, Y: mid - up, Px: coverPx, Least: least, Looks: leaves.Slanted, Room: room})
		case name.Typed != "":
			out = append(out, leaves.Text{Words: name.Typed, X: left, Y: mid - up, Px: namePx, Least: least, Looks: leaves.Bold, Room: room, Cut: true})
		default:
			out = append(out, leaves.Hand{Strokes: name.Strokes, X: left, Y: mid - up - hand, W: room, H: hand + up, Most: letter})
		}
		if t.Rating == leaves.NoRating {
			return append(out, leaves.Text{Words: "no rating yet", X: left, Y: mid + below, Px: notPx, Least: least, Room: room})
		}
		return append(out, leaves.Rated(left+disc, mid+down, disc, step, t.Rating, record.MostRating)...)
	}
}

// opens is an arrow to the right; a tap anywhere about it does what it is for.
func opens(act leaves.Act) leaves.Drawing {
	const wide, high, edge = 20, 18, 6
	return func(r leaves.Room) []leaves.Mark {
		x, y := (r.W-wide)/2, r.H/2
		return []leaves.Mark{leaves.Poly{At: [][2]float64{{x, y - high}, {x + wide, y}, {x, y + high}}, Edge: edge}, leaves.Tap{W: r.W, H: r.H, Act: act}}
	}
}

// blinds is the list of the blind tastings.
func (b *Book) blinds(from int) leaves.Leaf {
	const wide, tall = 14, 13
	var rows []leaves.Item
	for _, e := range b.mine.All(MyBlind) {
		how := map[string]string{"": "not begun yet", numbered: "ready for a helper"}[e.Facts[stage]]
		switch {
		case how != "":
		case b.shows(e):
			how = "the names show"
		default:
			how = "the names are covered"
		}
		rows = append(rows, leaves.Item{Name: record.Said(e), Under: count(howMany(e), "chocolates") + ", " + how, Act: b.mine.Opens(e)})
	}
	over := []leaves.Block{says("A blind tasting has its pieces by number, their names covered until the last one has a rating.")}
	return compendium.List{
		Title: "Blind tastings", Kind: diary.Yours, Credit: b.mine.Ours(), Rows: rows, Wide: wide, Tall: tall, Over: over, Middle: b.mine.Homeward(), Foot: []leaves.Button{b.begins("New blind tasting", MyBlind)},
	}.Leaf(from)
}
