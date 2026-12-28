// Package shot draws the app's screens as the tablet shows them, one of each in both layouts. They are the
// pictures in the README and on the project site, written by cmd/screenshot; they are also how a change to a
// screen is looked at.
package shot

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkcacao/internal/application"
	"inkcacao/internal/ui/look"
)

// Screen is a page by the name of its drawing.
type Screen struct {
	Name string
	At   leaves.Link
}

// All are the screens that were drawn before the app was written (LAYOUT-FRONT-MOCKUP.svg and the rest).
func All(b *application.Book) []Screen {
	see := func(name, ref string) Screen { return Screen{name, b.Leads(told.Ref(ref))} }
	home := func(name string, s leaves.Subject) Screen { return Screen{name, leaves.At(s, "", "")} }
	return []Screen{
		{"front", leaves.Link{}},
		home("world", application.World), see("countries", "page/countries"), see("country", "country/GH"), see("harvests", "page/harvests"),
		home("plant", application.Plant), see("flower", "page/flower"), see("pod", "page/pod"), see("names", "page/names"), see("origin", "page/origin"),
		see("relatives", "page/relatives"), see("relative", "species/grandiflorum"), see("pests", "page/pests"), see("pest", "pest/black-pod"),
		home("steps", application.Pod), see("step", "step/s-ferment"), see("heap", "page/heap"), see("machines", "page/machines"), see("press", "machine/press"), see("temperer", "machine/temperer"),
		home("chocolate", application.Chocolate), see("kind", "kind/milk"), see("law", "page/law"), see("inside", "page/inside"),
		home("drinks", application.Drinks), see("drink", "drink/popo"),
		home("crystals", application.Crystals), see("tempering", "page/tempering"), see("bloom", "page/bloom"), see("fat", "page/fat"),
		home("science", application.Science), see("principle", "principle/yield-stress"), see("flow", "page/flow"), see("aroma", "page/aroma"),
		home("theobromine", application.Theobromine), see("value", "page/differ"), see("study", "page/study"),
		home("workshop", application.Workshop), see("technique", "technique/t-seed"), see("fault", "fault/f-seizing"),
		see("recipes", "page/recipes"), see("recipe", "recipe/truffles"), see("recipe-sugar", "recipe/farmer-caramels"),
		home("history", application.History), see("moment", "moment/lindts-conche"), see("moment-labour", "moment/children-at-work-on-cocoa-farms"),
		{"people", leaves.At(application.History, compendium.PeopleView, "")}, see("person", "person/peter"), see("first", "page/first"), see("custom", "custom/molinillo"), see("patents", "page/patents"),
		home("laboratory", application.Laboratory), see("scaler", "page/scaler"), {"scaler-cups", leaves.At(application.Laboratory, compendium.TimesView, "")},
		see("mix", "page/mix"), see("percent", "page/percentage"), see("ganache", "page/ganache"), see("amount", "page/amount"), see("temperature", "page/temperature"),
	}
}

// Fresh are the experiments as they first start.
type Fresh struct{}

func (Fresh) Read() (application.Settings, error) { return nil, nil }
func (Fresh) Write(application.Settings) error    { return nil }

// Draw draws some screens over a book.
func Draw(b *application.Book, of []Screen, about screens.About, pictures atlas.Pictures, log logging.Logger) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range of {
			d := leaves.Open(b, Fresh{}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
			if s.At.Subject != 0 {
				d.Do(leaves.To(s.At))
			}
			out = append(out, shots.Of("inkcacao", s.Name, l, leaf.Shown(d, p, "").Frame))
		}
	}
	return out, nil
}
