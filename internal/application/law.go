package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkcacao/internal/domain/measured"
)

// lawful is whose the laws are.
const lawful = "SI 2003/1659 and Directive 2000/36/EC, OGL v3.0. 21 CFR 163, public domain. Read as they stood on the day named on the page of each."

// unlike is why the American measure cannot stand beside the English one (FR-044).
const unlike = "The two do not measure the same thing: chocolate liquor is ground nib with its fat; cocoa solids are counted dry."

// wordDial is the word whose laws are shown.
const wordDial = "chocolate.word"

// milkWord is the word that shows at first.
const milkWord = 1

// words are what a law may let a chocolate be called, each with the laws that say so.
var words = []struct {
	word string
	laws []string
}{
	{"chocolate", []string{"england-chocolate", "eu-chocolate", "us-sweet-chocolate-semisweet-or-bittersweet"}},
	{"milk chocolate", []string{"england-milk-chocolate", "us-milk-chocolate"}},
	{"family milk chocolate", []string{"england-family-milk-chocolate-or-milk-chocolate", "eu-family-milk-chocolate"}},
	{"white chocolate", []string{"england-white-chocolate", "eu-white-chocolate", "us-white-chocolate"}},
	{"couverture", []string{"england-couverture", "england-milk-couverture"}},
	{"gianduja", []string{"england-gianduja-nut-chocolate", "england-gianduja-nut-milk-chocolate"}},
	{"cocoa powder", []string{"england-cocoa-powder", "england-fat-reduced-cocoa-powder", "us-breakfast-cocoa", "us-cocoa"}},
	{"drinking chocolate", []string{"england-drinking-chocolate", "england-powdered-chocolate", "england-chocolate-a-la-taza", "england-chocolate-familiar-a-la-taza"}},
}

// lawOf is what a law asks for, by its ID; an empty one where it names no share.
func (b *Book) lawOf(id string) measured.Law {
	i := slices.IndexFunc(b.Laws, func(l measured.Law) bool { return l.ID == id })
	if i < 0 {
		return measured.Law{}
	}
	return b.Laws[i]
}

func percent(v float64) string { return leaves.Exact(v) + "%" }

// lawFills tell the places apart.
var lawFills = map[string]leaves.Fill{"England": {Hue: leaves.Orange}, "European Union": {Hue: leaves.Yellow, Pattern: "dots"}, "United States": {Hue: leaves.Cyan, Pattern: "up"}}

// shares are the bars of a law, each a share of the whole.
func shares(l measured.Law, low, most int) leaves.Draw {
	const all = 100
	var of []across
	for _, s := range l.Shares {
		of = append(of, across{name: s.Of, said: s.Bound + " " + percent(s.Percent), value: s.Percent})
	}
	return barred{left: 530, right: 270, top: all, fill: lawFills[l.Where], low: low, most: most}.of(of)
}

// word is what may be called by one word, law by law, each on its own scale (FR-044).
func (b *Book) word(d leaves.Reckoner) leaves.Leaf {
	w := words[d.At(wordDial)]
	var bars []leaves.Block
	refs := make([]told.Ref, len(w.laws))
	for i, id := range w.laws {
		l := b.lawOf(id)
		title := l.Where
		if l.Word != w.word {
			title += ": " + l.Word
		}
		bars = append(bars, bar(title, ""), shares(l, 54, 80))
		refs[i] = told.Ref(law + "/" + id)
	}
	setting := leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(wordDial, "The word", func(v float64) string { return words[int(v)].word })}}}
	setting.Rows[0][0].Limits = count(len(words), "words")
	told := []leaves.Block{says("Each bar is a share of the whole. A law gives a least or a most; a maker chooses within it.")}
	if slices.ContainsFunc(w.laws, func(id string) bool { return strings.HasPrefix(id, "us-") }) {
		told = append(told, says("Chocolate liquor in the American law is ground nib with its fat. Cocoa solids in the English law are counted dry, with the fat in them. The two cannot stand on one scale."))
	}
	told = flat(append(told, says("The names on this page tell what a word may be used for in one place. They tell neither sweetness nor quality.")), b.pages.See("The law's own words", refs...))
	return leaves.Leaf{
		Title: "What may be called " + w.word + "?", Kind: compendium.Sourced, Credit: lawful, Middle: back(Chocolate),
		Wide: []leaves.Column{{Share: 1.35, Blocks: bars}, {Share: 1, Blocks: append([]leaves.Block{setting}, told...)}}, Tall: flat([]leaves.Block{setting}, bars, told),
		Foot: []leaves.Button{way("All the words", Chocolate, wordsView, ""), way("All the laws", Chocolate, lawsView, "")},
	}
}

func (b *Book) wordList(d leaves.Reckoner) leaves.Leaf {
	rows := leaves.Items{Low: 90, Most: 130}
	for i, w := range words {
		name := capital(w.word)
		if i == d.At(wordDial) {
			name += " (showing)"
		}
		rows.Rows = append(rows.Rows, leaves.Item{Name: name, End: count(len(w.laws), "laws"), Act: leaves.To(leaves.At(Chocolate, wordView, ""), leaves.Preset{Dial: wordDial, To: i})})
	}
	return both(leaves.Leaf{Title: "Which word?", Kind: compendium.Sourced, Credit: lawful, Middle: way("Word by word", Chocolate, wordView, "")}, rows)
}

// law is the page of one, in its own words.
func (b *Book) law(id string) (leaves.Leaf, bool) {
	return b.thing(law, id, b.all(law), func(t *almanac.Thing, p *compendium.Page) {
		l := b.lawOf(id)
		if len(l.Shares) > 0 {
			p.More = append(p.More, bar("The shares it names", ""), shares(l, 60, 96))
		}
		p.Credit = "Read on the day named; a law may have changed since."
	})
}
