package application

import (
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Chocolate.
const (
	kindView     = "kind"
	kindsView    = "kinds"
	productView  = "product"
	productsView = "products"
	sweetView    = "sweet"
	sweetsView   = "sweets"
	lawView      = "law"
	lawsView     = "laws"
	wordView     = "word"
	wordsView    = "words"
	insideView   = "inside"
	foodsView    = "foods"
	tablesView   = "tables"
)

// notByLaw is the group of what is not chocolate by law.
const notByLaw = "Not chocolate by law"

func (b *Book) chocolate(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.fourGroups(), true
	case kindsView:
		return b.list("Kinds of chocolate", kind, b.all(kind), at.From, back(Chocolate)), true
	case kindView:
		return b.thing(kind, at.ID, b.all(kind), b.used(kind))
	case productsView:
		return b.list("From the bean", product, b.all(product), at.From, back(Chocolate)), true
	case productView:
		return b.thing(product, at.ID, b.all(product), b.used(product))
	case sweetsView:
		return b.list("Sweets made of it", sweet, b.all(sweet), at.From, back(Chocolate)), true
	case sweetView:
		return b.thing(sweet, at.ID, b.all(sweet), b.used(sweet))
	case lawsView:
		rows := b.pages.Rows(law, b.all(law))
		return compendium.List{Title: "What the law says", Credit: lawful, Rows: rows, Wide: 14, Tall: 14, Middle: way("Word by word", Chocolate, wordView, "")}.Leaf(at.From), true
	case lawView:
		return b.law(at.ID)
	case wordView:
		return b.word(d), true
	case wordsView:
		return b.wordList(d), true
	case insideView:
		return b.inside(at.From, d), true
	case foodsView:
		return b.foodList(at.From, d), true
	case tablesView:
		return b.foodTables(d), true
	}
	return leaves.Leaf{}, false
}

// cards are some of a sort, each with its photograph; one that has none shows the first it says of itself.
func (b *Book) cards(sort string, across int, ids ...string) leaves.Grid {
	out := leaves.Grid{Across: across, Gap: 12, Px: 36, Low: 230}
	for _, t := range b.some(sort, ids...) {
		card := leaves.Card{Name: t.Name, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(sort + "/" + t.ID))}
		if !card.Picture.Has() {
			card.Says = t.Says()[:1]
		}
		out.Cards = append(out.Cards, card)
	}
	return out
}

// fourGroups is the page Chocolate opens on (FR-042).
func (b *Book) fourGroups() leaves.Leaf {
	var not []leaves.Item
	for _, t := range b.Almanac.Group(kind, notByLaw) {
		not = append(not, leaves.Item{Name: t.Name, Under: t.Under, Act: b.pages.Act(told.Ref(kind + "/" + t.ID))})
	}
	kinds := []leaves.Block{bar("Kinds of chocolate", figure(len(b.all(kind))-len(not))), b.cards(kind, 4, "dark", "milk", "white", "ruby", "couverture", "raw", "aerated", "gianduja"), bar(notByLaw, figure(len(not))), leaves.Items{Rows: not, Low: 76, Most: 100}}
	from := []leaves.Block{bar("From the bean", figure(len(b.all(product)))), b.cards(product, 2, "liquor", "butter", "powder", "chips")}
	sweets := []leaves.Block{bar("Sweets made of it", figure(len(b.all(sweet)))), b.cards(sweet, 2, "truffle", "praline", "dragee", "mendiant")}
	return leaves.Leaf{
		Title: "Chocolate", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 2, Blocks: kinds}, {Share: 1, Blocks: from}, {Share: 1, Blocks: sweets}},
		Tall: append(kinds[:len(kinds):len(kinds)], leaves.Split{Weight: 1, Gap: 20, Parts: []leaves.Column{{Share: 1, Blocks: from}, {Share: 1, Blocks: sweets}}}),
		Foot: []leaves.Button{way("Kinds", Chocolate, kindsView, ""), way("From the bean", Chocolate, productsView, ""), way("Sweets", Chocolate, sweetsView, ""), way("What the law says", Chocolate, wordView, "")},
	}
}

// used adds to the page of a thing what the law calls it and its recipes (FR-043).
func (b *Book) used(sort string) func(*almanac.Thing, *compendium.Page) {
	return func(t *almanac.Thing, p *compendium.Page) {
		p.Shots = 1
		own := *t
		own.See = nil
		rows := leaves.Items{Low: 56, Most: 80}
		for _, ref := range t.See {
			of, id := ref.Of()
			if of != law {
				own.See = append(own.See, ref)
				continue
			}
			if l := b.lawOf(id); len(l.Shares) > 0 && len(rows.Rows) < lawsShown {
				s := l.Shares[0]
				rows.Rows = append(rows.Rows, leaves.Item{Name: l.Where + ": " + strings.ToLower(s.Of[:1]) + s.Of[1:], End: s.Bound + " " + percent(s.Percent), Act: b.pages.Act(ref)})
			}
		}
		p.Thing = &own
		if len(own.See) < len(t.See) {
			p.See = append(p.See, "page/law")
		}
		if len(rows.Rows) > 0 {
			p.More = append(p.More, bar("What the law asks for", ""), rows)
			if t.ID == "milk" {
				p.More = append(p.More, says(unlike))
			}
		}
		p.More = append(p.More, b.made(told.Ref(sort+"/"+t.ID), recipesShown-len(rows.Rows))...)
	}
}

// How many laws the page of a thing names and how many of its recipes, fewer by one for each law.
const (
	lawsShown    = 2
	recipesShown = 3
)

// made are the recipes of a thing: a few of them with the way to them all.
func (b *Book) made(of told.Ref, few int) []leaves.Block {
	all := b.Almanac.Making(of)
	if len(all) == 0 {
		return nil
	}
	out := []leaves.Block{bar("Recipes", figure(len(all))), leaves.Items{Rows: b.pages.RecipeRows(all[:min(few, len(all))]), Low: 66, Most: 96}}
	if len(all) > few {
		out = append(out, leaves.See{Ways: []leaves.Button{way("All its recipes", Workshop, ofView, string(of))}})
	}
	return out
}
