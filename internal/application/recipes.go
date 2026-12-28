package application

import (
	"strconv"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// recipeGroups are the groups of the recipes in the data, in the order of the page of them (FR-066).
var recipeGroups = []string{"Sweets, today", "Sweets, old books", "Drinks", "Sauces", "Desserts", "Old proportions", "Laboratories"}

const cookbook = "Wikibooks Cookbook, CC BY-SA 4.0. Old books: Project Gutenberg, public domain."

// columned is how many groups of recipes are written out on the page of them.
const columned = 2

func (b *Book) inGroup(name string) []*almanac.Recipe {
	return b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool { return r.Group == name })
}

// recipes is the page of them all: the sweets by name, the other groups by their number (FR-066).
func (b *Book) recipes() leaves.Leaf {
	const wide, tall = 12, 14
	column := func(name string, n int) leaves.Column {
		of := b.inGroup(name)
		rows := leaves.Items{Low: 62, Most: 92}
		for _, r := range of[:min(n, len(of))] {
			rows.Rows = append(rows.Rows, leaves.Item{Name: r.Name, Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + r.ID))})
		}
		return leaves.Column{Share: 1, Blocks: []leaves.Block{bar(name, figure(len(of))), rows}}
	}
	more := leaves.Items{Low: 76, Most: 110}
	out := leaves.Leaf{Title: "Recipes", Kind: compendium.Sourced, Credit: cookbook, Middle: back(Workshop)}
	for i, name := range recipeGroups {
		if act := leaves.To(leaves.At(Workshop, groupedView, figure(i))); i < columned {
			out.Foot = append(out.Foot, leaves.Button{Label: name, Act: act})
		} else {
			more.Rows = append(more.Rows, leaves.Item{Name: name, End: figure(len(b.inGroup(name))), Act: act})
		}
	}
	rest := []leaves.Block{bar("More", ""), more, says("Old recipes stand as they were printed, with their old amounts."), says("Boiled sugar burns badly: every recipe that boils it says so first.")}
	out.Wide = []leaves.Column{column(recipeGroups[0], wide), column(recipeGroups[1], wide), {Share: 1, Blocks: rest}}
	out.Tall = append([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{column(recipeGroups[0], tall), column(recipeGroups[1], tall)}}}, rest...)
	return out
}

func (b *Book) recipeList(title string, of []*almanac.Recipe, from int, over ...leaves.Block) leaves.Leaf {
	const wide, tall = 12, 13
	return compendium.List{Title: title, Credit: cookbook, Rows: b.pages.RecipeRows(of), Wide: wide, Tall: tall, Over: over, Middle: way("Recipes", Workshop, recipesView, "")}.Leaf(from)
}

func (b *Book) grouped(id string, from int) (leaves.Leaf, bool) {
	i, err := strconv.Atoi(id)
	if err != nil || i < 0 || i >= len(recipeGroups) {
		return leaves.Leaf{}, false
	}
	return b.recipeList(recipeGroups[i], b.inGroup(recipeGroups[i]), from), true
}

// recipesOf are the recipes of one thing.
func (b *Book) recipesOf(ref told.Ref, from int) (leaves.Leaf, bool) {
	of := b.Almanac.Making(ref)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	return b.recipeList("Recipes: "+b.Almanac.One(ref).Name, of, from, b.pages.See("Read about it", ref)...), true
}

// recipe is the page of one, which leads to it made more or less (FR-067, FR-068, FR-070).
func (b *Book) recipe(id string, from int) (leaves.Leaf, bool) {
	var foot []leaves.Button
	if times, can := b.lab.Times(id); can {
		foot = append(foot, times)
	}
	return b.pages.Recipe(id, from, foot...)
}
