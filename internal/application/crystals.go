package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/machines"
	"inkcacao/internal/domain/measured"
)

// The views of Crystals.
const (
	formView       = "form"
	temperingView  = "tempering"
	othersView     = "others"
	workingView    = "working"
	bloomView      = "bloom"
	microscopeView = "microscope"
	fatView        = "fat"
)

// The dials of Crystals: the chocolate that is tempered and the sample of cocoa butter.
const (
	temperDial = "crystals.chocolate"
	fatDial    = "crystals.fat"
)

// The photographs of Crystals.
const (
	soundShot = "couverture-chocolate-samples-tempered-and-untempered"
	bloomShot = "fat-bloom"
	microShot = "fettreif"
)

const secondHand = "The figures of 1966 and 1976 are quoted by later papers, not read in the originals."

// formFills tell the six forms apart.
var formFills = map[string]leaves.Fill{
	"I": sugarFill, "II": {Hue: leaves.Cyan, Pattern: "level"}, "III": {Hue: leaves.Green, Pattern: "grid"}, "IV": {Hue: leaves.Orange, Pattern: "up"}, "V": {Hue: leaves.Yellow}, "VI": {Hue: leaves.Purple, Pattern: "level"},
}

// The papers whose melting points are shown; barisic is not among the studies, since only a few of its figures are.
const (
	barisic       = "Barišić and others, 2019"
	meltingPapers = "Chen and others, 2021; Declerck and others, 2021; " + barisic
)

// sourceShapes tell apart the sources of a melting point.
var sourceShapes = map[string]leaves.Shape{"Wille and Lutton, 1966": leaves.Round, "Lovegren and others, 1976": leaves.Square, "Wikipedia": leaves.Diamond, barisic: leaves.Up}

func (b *Book) crystalsRack(r dials.Rack) {
	c := upTo(len(b.Sets.Of(tempered)) - 1)
	c.First = slices.IndexFunc(b.Sets.Of(tempered), func(t measured.Temper) bool { return t.Name == milk36 })
	r[temperDial], r[fatDial] = c, upTo(len(b.Sets.Fats)-1)
}

func (b *Book) crystals(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.sixForms(), true
	case formView:
		return b.form(at.ID)
	case temperingView:
		return b.tempering(d), true
	case othersView:
		return b.otherSources(), true
	case workingView:
		return b.working(), true
	case bloomView:
		return b.bloom(), true
	case microscopeView:
		return b.microscope(), true
	case fatView:
		return b.fat(d), true
	}
	return leaves.Leaf{}, false
}

// sixForms is the melting point of each form as each source gives it (FR-050).
func (b *Book) sixForms() leaves.Leaf {
	chart := []leaves.Block{bar("Where each form of cocoa butter melts", ""), leaves.Draw{What: b.melts(b.Sets.Forms, ""), Low: 520, Weight: 3}, leaves.Draw{What: sources, Low: 100, Most: 100}, says("A bar spans the values of eight papers; a mark is one source. " + secondHand)}
	name := leaves.Name{Name: "One fat, six ways to pack"}
	words := append([]leaves.Block{leaves.Say{Words: b.words(principle, "melting", 0)}}, b.pages.See("See also", "form/V", "form/VI", "page/working")...)
	return leaves.Leaf{
		Title: "Crystals", Kind: compendium.Measured, Credit: "Papers: " + meltingPapers + ", CC BY 4.0. Words: " + compendium.Tellers(b.one(principle, "melting").Words) + ".",
		Wide: []leaves.Column{{Share: 1.8, Blocks: chart}, {Share: 1, Blocks: append([]leaves.Block{name}, words...)}}, Tall: flat([]leaves.Block{name}, chart, words),
		Foot: []leaves.Button{way("Tempering", Crystals, temperingView, ""), way("Bloom", Crystals, bloomView, ""), way("The fat itself", Crystals, fatView, "")},
	}
}

// melts is a line of temperature for each of some forms; a tap on one opens it, bar the one whose page this is.
func (b *Book) melts(of []measured.Form, here string) leaves.Drawing {
	const cold, hot, each, left, right, foot, name, px, r = 12, 38, 4, 170, 24, 60, 42, 32, 12
	return func(room leaves.Room) (out []leaves.Mark) {
		at := func(v float64) float64 { return left + (v-cold)/(hot-cold)*(room.W-left-right) }
		high, base := (room.H-foot-10)/float64(len(of)), room.H-foot
		for v := cold; v <= hot; v += each {
			out = append(out, leaves.Line(at(float64(v)), 0, at(float64(v)), base, 2, leaves.Grey), leaves.Text{Words: figure(v) + " °C", X: at(float64(v)), Y: base + 44, Px: px, Anchor: leaves.Middle})
		}
		for i, f := range of {
			y := high * float64(i)
			deep := min(high*.7, 150)
			mid := y + high/2
			out = append(out, leaves.Text{Words: "Form " + f.Form, Y: mid + 14, Px: name, Looks: leaves.Bold}, leaves.Box(at(f.Range[0]), mid-deep/2, at(f.Range[1])-at(f.Range[0]), deep, formFills[f.Form], 4))
			for k, m := range f.Marks {
				apart := (float64(k) - float64(len(f.Marks)-1)/2) * deep / float64(len(f.Marks))
				out = append(out, leaves.Dot(at(m.Celsius), mid+apart, sourceShapes[m.Source], leaves.White, r)...)
			}
			out = append(out, leaves.Line(0, y+high, room.W, y+high, 2, leaves.Grey))
			if f.Form != here {
				out = append(out, leaves.Tap{Y: y, W: room.W, H: high, Act: b.pages.Act(told.Ref(form + "/" + f.Form))})
			}
		}
		return out
	}
}

// sources is which mark is which source's.
func sources(r leaves.Room) (out []leaves.Mark) {
	const across, first, down, px = 2, 26, 48, 34
	for i, s := range []string{"Wille and Lutton, 1966", "Lovegren and others, 1976", "Wikipedia", barisic} {
		x, y := 20+r.W/across*float64(i%across), float64(first+down*(i/across))
		out = append(append(out, leaves.Dot(x, y, sourceShapes[s], leaves.White, 13)...), leaves.Text{Words: s, X: x + 28, Y: y + 12, Px: px, Room: r.W/across - 50, Least: 30})
	}
	return out
}

// form is the page of one, with what each source gives for it.
func (b *Book) form(id string) (leaves.Leaf, bool) {
	return b.thing(form, id, b.all(form), func(t *almanac.Thing, p *compendium.Page) {
		i := slices.IndexFunc(b.Sets.Forms, func(f measured.Form) bool { return f.Form == id })
		f := b.Sets.Forms[i]
		table := leaves.Table{Heads: []string{"Source", "melts at, °C"}, Shares: []float64{2, 1}, Low: 60, Most: 84, Rows: [][]string{{"Eight papers together", spanned(f.Range)}}}
		for _, m := range f.Marks {
			table.Rows = append(table.Rows, []string{b.sourced(m.Source), leaves.Exact(m.Celsius)})
		}
		p.Title, p.Kind = "Form "+id, compendium.Measured
		p.First = append(p.First, table, says(secondHand))
		p.More = append(p.More, bar("On the line of temperature", ""), leaves.Draw{What: b.melts(b.Sets.Forms, id), Low: 460, Most: 800, Weight: 1}, leaves.Draw{What: sources, Low: 100, Most: 100})
		p.Credit = "Papers: " + meltingPapers + ", CC BY 4.0."
	})
}

// bloom is the two that look alike, told apart (FR-053).
func (b *Book) bloom() leaves.Leaf {
	table := leaves.Table{Heads: []string{"", "Bloom of fat", "Bloom of sugar"}, Shares: []float64{.8, 1.3, 1.3}, Px: 34, Low: 84, Most: 130, Rows: [][]string{
		{"What it is", "cocoa butter come to the surface", "sugar left when water dries"}, {"What brings it", "warmth that goes up and down, poor tempering", "damp"}, {"A drop of water", "stays as a drop", "goes flat and spreads"},
	}}
	name := leaves.Name{Name: "A pale film, two causes"}
	words := flat([]leaves.Block{table, leaves.Say{Words: b.words(principle, "bloom", 0)}, says("What looks like bloom may be either. No page here says whether a piece may be eaten.")},
		b.pages.See("See also", "fault/f-fatbloom", "fault/f-sugarbloom", "fault/f-untempered", "page/crystals"))
	one, other := b.pages.Shot(bloomShot, 300, 0, 1), b.pages.Shot(soundShot, 300, 0, 1)
	return leaves.Leaf{
		Title: "Bloom", Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(principle, "bloom").Words, bloomShot, soundShot), Middle: back(Crystals),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(one, other)}, {Share: 1.25, Blocks: append([]leaves.Block{name}, words...)}},
		Tall: append([]leaves.Block{name, leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: one}, {Share: 1, Blocks: other}}}}, words...),
		Foot: []leaves.Button{way("Under the microscope", Crystals, microscopeView, ""), way("When it goes wrong", Workshop, faultsView, "")},
	}
}

// microscope is the crystals of a bloom of fat with the bar that tells their size, beside a drawing of both
// blooms (FR-053).
func (b *Book) microscope() leaves.Leaf {
	m := machines.One(bloomed)
	left := append(b.pages.Shot(microShot, 520, 0, 1), says("The bar in the photograph is 50 micrometres long, a twentieth of a millimetre."))
	var right []leaves.Block
	for _, s := range m.Stages[1:] {
		right = append(right, bar(capital(s.Name), ""), leaves.Draw{What: cut(m, s, true), Low: 300, Weight: 1}, says(s.Says))
	}
	right = append(right, keyed(m.Stages[1], 3)...)
	return beside(leaves.Leaf{
		Title: "Bloom, close to", Kind: compendium.Schematic, Credit: drawn + " Not to scale. " + b.pages.Credit(nil, microShot), Middle: way("Bloom", Crystals, bloomView, ""),
	}, 1, left, right)
}

// partsWide is the room for the names of the acids and for those of the fats.
const partsWide, letters = 200, 225

// fat is one sample of cocoa butter: what it is made of (FR-054).
func (b *Book) fat(d leaves.Reckoner) leaves.Leaf {
	const least, most = .5, 8
	f := b.Sets.Fats[d.At(fatDial)]
	chart := func(of []measured.Part, left float64, fill leaves.Fill) leaves.Block {
		of = slices.Clone(of)
		slices.SortStableFunc(of, func(a, z measured.Part) int { return cmp.Compare(z.Percent, a.Percent) })
		of = slices.DeleteFunc(of, func(p measured.Part) bool { return p.Percent < least })
		top, _ := leaves.Nice(of[0].Percent)
		var rows []across
		for _, p := range of[:min(most, len(of))] {
			rows = append(rows, across{name: p.Name, said: p.Printed + "%", value: p.Percent})
		}
		return barred{left: left, right: 140, top: top, fill: fill, low: 58, most: 84, weight: 1}.of(rows)
	}
	setting := d.Setting(fatDial, "The sample", func(v float64) string { return b.Sets.Fats[int(v)].Name })
	setting.Limits = count(len(b.Sets.Fats), "samples")
	left, right := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{setting}}}}, []leaves.Block(nil)
	if len(f.Triglycerides) > 0 {
		left = append(left, bar("Three acids to one molecule", ""), chart(f.Triglycerides, letters, butterFill), says("P is palmitic acid, O oleic acid, S stearic acid, L linoleic acid, A arachidic acid. POS holds one each of the first three."))
	}
	if len(f.Acids) > 0 {
		right = append(right, bar("The acids on their own", ""), chart(f.Acids, partsWide, chocoFill))
	}
	right = append(right, says("One sample, in "+f.Unit+". Another sample may differ; no chart here mixes two."), leaves.Say{Words: b.words(principle, "cocoa-butter", 0)})
	right = append(right, b.pages.See("See also", "molecule/stearic-acid", "molecule/oleic-acid", "molecule/palmitic-acid", "page/crystals")...)
	return beside(leaves.Leaf{Title: "The fat itself", Kind: compendium.Measured, Credit: b.paper(f.Study) + ", " + b.licence(f.Study) + ". " + notYours, Middle: back(Crystals), Foot: []leaves.Button{way("The study", Science, studyView, f.Study)}}, 1, left, right)
}
