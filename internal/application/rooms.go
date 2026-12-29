package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/told"
)

func room(name string, s leaves.Subject, view, id string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, id)}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"countries":   room("Countries", World, listView, ""),
	"flower":      room("Flower and midge", Plant, flowerView, ""),
	"relatives":   room("The relatives", Plant, relativesView, ""),
	"pests":       room("Pests and diseases", Plant, pestsView, ""),
	"machines":    room("Machines and tools", Pod, machinesView, ""),
	"world":       room("Where cacao is harvested", World, "", ""),
	"harvests":    room("Harvests over the years", World, harvestsView, ""),
	"pod":         room("Pod, cut across", Plant, podView, ""),
	"names":       room("What a name tells", Plant, namesView, ""),
	"origin":      room("Where it began", Plant, originView, ""),
	"steps":       room("Pod to bar", Pod, "", ""),
	"heap":        room("Days in the heap", Pod, heapView, ""),
	"dryers":      room("Drying, by a study", Pod, dryersView, ""),
	"roasts":      room("Roasting, by a study", Pod, roastsView, ""),
	"law":         room("What the law says", Chocolate, wordView, ""),
	"inside":      room("What is in it", Chocolate, insideView, ""),
	"crystals":    room("Six forms", Crystals, "", ""),
	"tempering":   room("Tempering, step by step", Crystals, temperingView, ""),
	"working":     room("Melting is not working", Crystals, workingView, ""),
	"bloom":       room("Bloom", Crystals, bloomView, ""),
	"fat":         room("The fat itself", Crystals, fatView, ""),
	"flow":        room("How five chocolates flow", Science, flowView, ""),
	"aroma":       room("Aroma of five beans", Science, aromaView, ""),
	"theobromine": room("Theobromine", Theobromine, "", ""),
	"differ":      room("Why do the tables differ?", Theobromine, differView, ""),
	"study":       room("Forty-five bars, measured", Theobromine, barsView, ""),
	"recipes":     room("Recipes", Workshop, recipesView, ""),
	"first":       room("Who was first?", History, firstView, ""),
	"labour":      room("Labour and slavery", History, labourView, ""),
	"patents":     room("Patents", History, compendium.PatentsView, ""),
	"customs":     room("Customs", History, customsView, ""),
	"scaler":      room("Recipe scaler", Laboratory, compendium.ScalerView, ""),
	"mix":         room("Make-up of a mix", Laboratory, compendium.MixView, ""),
	"percentage":  room("Percentage worked out", Laboratory, percentView, ""),
	"ganache":     room("Ganache, by ratio", Laboratory, ganacheView, ""),
	"amount":      room("Theobromine in a piece", Laboratory, amountView, ""),
	"temperature": room("Temperature", Laboratory, compendium.WarmthView, ""),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// Leads is the way to a page by what the data calls it; the front page for what there is not.
func (b *Book) Leads(ref told.Ref) leaves.Link {
	to, _ := b.pages.Link(ref)
	return to.Link
}

// behind is, for each subject, whose words and figures it is told by, for About these figures (FR-004).
var behind = [][]string{
	{wiki, "Food and Agriculture Organization of the United Nations, FAOSTAT, CC BY 4.0", countries.Told},
	{wiki, kew, "The papers that Studies names"},
	{wiki, "The papers that Studies names", "Old books and patents, public domain"},
	{wiki, "The Cocoa and Chocolate Products (England) Regulations 2003 and Directive 2000/36/EC, OGL v3.0", "21 CFR 163, public domain", termed(foodTables...)},
	{wiki, cookbook},
	{meltingPapers + "; Kumbár and others, 2021, CC BY 4.0", wiki},
	{wiki, pubchem, "The papers that Studies names"},
	{termed(drugTables...), pubchem, "The papers that Studies names"},
	{wiki, cookbook, "NHS website and Food Standards Agency, Open Government Licence v3.0", "U.S. Food and Drug Administration, public domain"},
	{wiki, "Old books, public domain", "Patents of the United States and the United Kingdom, read on Google Patents"},
	{termed(usda), "Kumbár and others, 2021; Lapčíková and others, 2024, CC BY 4.0", "Food Standards Agency, Open Government Licence v3.0"},
	{"What you wrote and measured", "Harvests: " + fao, outlines},
}
