package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
)

const (
	openGovernment = "Open Government Licence v3.0"
	attributed     = "CC BY 4.0"
)

// terms are the terms of every food table that a figure is taken from.
var terms = map[string]string{
	"Ciqual 2025": attributed, "BLS 4.0": attributed, "Frida 6.1": attributed, "Australia AFCD 3": attributed,
	"UK CoFID 2021": openGovernment, usda: "public domain", americanTable: "public domain",
	"Canadian Nutrient File": "Open Government Licence Canada", "Swiss 7.1": "used with its source named",
}

// inFull is what a table asks to be called where its short name does not say it.
var inFull = map[string]string{"Swiss 7.1": "Swiss Food Composition Database 7.1, naehrwertdaten.ch"}

// foodTables are the tables of what is in a food; drugTables are those with theobromine or caffeine.
var (
	foodTables = []string{usda, "Ciqual 2025", "BLS 4.0", "Frida 6.1", "Australia AFCD 3", "UK CoFID 2021", "Swiss 7.1"}
	drugTables = []string{americanTable, "Canadian Nutrient File", "Australia AFCD 3", "Frida 6.1"}
)

// termed is food tables with their terms, those with the same terms named together.
func termed(tables ...string) string {
	var order []string
	named := map[string][]string{}
	for _, t := range tables {
		of := terms[t]
		if !slices.Contains(order, of) {
			order = append(order, of)
		}
		named[of] = append(named[of], cmp.Or(inFull[t], t))
	}
	var out []string
	for _, of := range order {
		out = append(out, leaves.Joined(named[of])+", "+of)
	}
	return strings.Join(out, "; ")
}
