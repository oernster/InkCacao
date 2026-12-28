package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"
)

// atoms is what the hues of the atoms stand for.
func atoms(across int, signs ...string) leaves.Key {
	names := map[string]leaves.Keyed{"C": {Fill: black, Words: "carbon"}, "N": {Fill: leaves.Fill{Hue: leaves.Blue}, Words: "nitrogen"}, "O": {Fill: leaves.Fill{Hue: leaves.Red}, Words: "oxygen"}, "H": {Fill: white, Words: "hydrogen"}}
	key := leaves.Key{Across: across}
	for _, s := range []string{"C", "N", "O", "H"} {
		if slices.Contains(signs, s) {
			key.Rows = append(key.Rows, names[s])
		}
	}
	return key
}

// held is a molecule by its ID; packed's own check has one for every molecule told of.
func (b *Book) atomsOf(id string) *molecules.Molecule {
	return b.Molecules[slices.IndexFunc(b.Molecules, func(m *molecules.Molecule) bool { return m.ID == id })]
}

// formula is one with its figures set low, as chemistry writes them.
func formula(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '₀' + r - '0'
		}
		return r
	}, s)
}

// signs are the elements of a molecule.
func signs(m *molecules.Molecule) (out []string) {
	for _, a := range m.Atoms {
		out = append(out, a.Sign)
	}
	return out
}

// shape is a molecule as a drawing; the atoms of some numbers are ringed.
func (b *Book) shape(id string, ringed ...int) leaves.Drawing {
	m := b.atomsOf(id)
	var out leaves.Molecule
	place := map[int]int{}
	for i, a := range m.Atoms {
		place[a.N] = i
		out.Atoms = append(out.Atoms, leaves.Atom{Sign: a.Sign, X: a.X, Y: a.Y, Marked: slices.Contains(ringed, a.N)})
	}
	for _, o := range m.Bonds {
		out.Bonds = append(out.Bonds, leaves.Bond{A: place[o.From], B: place[o.To], Order: o.Order})
	}
	return out.Draw
}

// extraMethyl is the carbon of the methyl group that caffeine has and theobromine has not: the one on the
// nitrogen that stands between two carbons with a double-bonded oxygen each (FR-060). -1 where there is none.
func extraMethyl(m *molecules.Molecule) int {
	near := func(n int) (out []molecules.Bond) {
		for _, o := range m.Bonds {
			switch n {
			case o.From:
				out = append(out, o)
			case o.To:
				out = append(out, molecules.Bond{From: n, To: o.From, Order: o.Order})
			}
		}
		return out
	}
	oxo := func(n int) bool {
		return slices.ContainsFunc(near(n), func(o molecules.Bond) bool { return o.Order == 2 && m.Atom(o.To).Sign == "O" })
	}
	for _, a := range m.Atoms {
		if a.Sign != "N" {
			continue
		}
		methyl, between := -1, 0
		for _, o := range near(a.N) {
			switch {
			case oxo(o.To):
				between++
			case m.Atom(o.To).Sign == "C":
				methyl = o.To
			}
		}
		if between == 2 && methyl >= 0 {
			return methyl
		}
	}
	return -1
}

func (b *Book) moleculeList(from int) leaves.Leaf {
	const wide, tall = 12, 12
	all := b.all(molecule)
	cards := func(each, across int) []leaves.Block {
		of := leaves.PartOf(len(all), each, from)
		grid := leaves.Grid{Across: across, Low: 240}
		for _, t := range all[of.From:of.To] {
			grid.Cards = append(grid.Cards, leaves.Card{Name: t.Name, Under: []string{formula(b.atomsOf(t.ID).Formula)}, Draw: b.shape(t.ID), Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
		}
		return []leaves.Block{grid, atoms(4, "C", "N", "O", "H")}
	}
	return leaves.Leaf{
		Title: "Molecules", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ".", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: cards(wide, 4)}}, Tall: cards(tall, 3),
	}
}

func (b *Book) molecule(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	m := b.atomsOf(id)
	facts := leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}
	for _, f := range t.Facts {
		if f.Name != "Formula" {
			facts.Rows = append(facts.Rows, [2]string{f.Name, f.Value})
		}
	}
	drawing := []leaves.Block{leaves.Draw{What: b.shape(id), Low: 420, Weight: 1}, atoms(4, signs(m)...)}
	words := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}, facts}
	if len(t.Words) > 0 {
		words = append(words, leaves.Say{Words: t.Says()})
	}
	words = flat(append(words, says("The places of its atoms are those PubChem records, laid flat.")), b.pages.See("See also", t.See...))
	credit := "Molecule: " + pubchem + "."
	if len(t.Words) > 0 {
		credit += " Words: " + compendium.Tellers(t.Words) + "."
	}
	return b.own(molecule, t, b.all(molecule), beside(leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: credit}, 1.4, drawing, words)), true
}
