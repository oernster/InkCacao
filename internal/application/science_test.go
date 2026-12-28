package application_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkcacao/internal/application"
	"inkcacao/internal/domain/flow"
	"inkcacao/testkit"
)

// FR-056: every principle in one of the seven groups; nothing of illness, medicines or how much is safe.
func TestThePrinciples(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Science, "")), "Seven groups", "What is in the bean", "Fermenting", "Roasting", "Flow", "Taste and aroma", "The bar in the mouth", "Keeping")
	never := regexp.MustCompile(`(?i)\b(disease|medicine|cure[sd]?|safe to eat|healthy|blood pressure|daily (dose|intake))\b`)
	for _, id := range ids("principle") {
		p := see(t, "principle/"+id)
		if found := never.FindString(p.Says()); found != "" {
			t.Errorf("%s speaks of %q", id, found)
		}
	}
	for i := range 7 {
		page(t, leaves.At(application.Science, "group", strconv.Itoa(i+1)))
	}
}

// FR-057: the cocoa percentage leads to its experiment.
func TestOnePrinciple(t *testing.T) {
	t.Parallel()
	goes(t, see(t, "principle/percentage"), "page/percentage")
	holds(t, see(t, "principle/yield-stress"), "Grains in fat", "not to scale")
}

// FR-058: the three yields of one dark chocolate at 40 °C; nothing is drawn beyond what was measured.
func TestHowChocolateFlows(t *testing.T) {
	t.Parallel()
	dark := page(t, at(application.Science, "one-flow"), to("flow.chocolate", 1))
	holds(t, dark, "27.73", "20.29", "8.695")
	holds(t, page(t, at(application.Science, "flow")), "Every line starts above zero", "1 to 500 per second", "5.355", "1.848")
	for _, celsius := range []int{36, 40, 44} {
		for _, f := range testkit.Held().Sets.Flowing(celsius) {
			for _, speed := range []float64{.9, 501} {
				if _, known := f.Stress(flow.Casson, speed); known {
					t.Errorf("%s has a stress at %v per second", f.Chocolate, speed)
				}
			}
		}
	}
	for i := range testkit.Book().Rack()["flow.equation"].Most + 1 {
		page(t, at(application.Science, "flow"), to("flow.equation", i))
	}
}

// FR-059: how far each compound stands above the least a nose can tell, bean by bean.
func TestWhatItSmellsOf(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Science, "aroma")), "Catongo", "Methional", "potato", "644", "351", "tenfold", "Many times over does not mean many times as strong")
	for i := range testkit.Book().Rack()["aroma.bean"].Most + 1 {
		page(t, at(application.Science, "aroma"), to("aroma.bean", i))
	}
	for _, view := range []string{"beans", "smells"} {
		if len(every(t, at(application.Science, view))) == 0 {
			t.Errorf("no page of %s", view)
		}
	}
}

// Every molecule and every study with its page and its table.
func TestMoleculesAndStudies(t *testing.T) {
	t.Parallel()
	for _, id := range ids("molecule") {
		holds(t, see(t, "molecule/"+id), "Formula", "Molar mass", "PubChem")
	}
	for _, id := range ids("study") {
		holds(t, see(t, "study/"+id), "Journal", "Licence")
	}
	for _, table := range testkit.Held().Tables {
		for from := 0; from < len(table.Rows); from++ {
			at := leaves.At(application.Science, "table", table.ID)
			at.From = from
			page(t, at)
		}
	}
	page(t, at(application.Science, "molecules"))
	page(t, at(application.Science, "studies"))
}

// FR-060: seven atoms of carbon in the one, eight in the other, with the one group marked.
func TestTwoMolecules(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Theobromine, "")), "C₇H₈N₄O₂", "C₈H₁₀N₄O₂", "180.16 g/mol", "194.19 g/mol", "one methyl group more, ringed in the drawing", "They say nothing of how much to eat.")
	for _, m := range testkit.Held().Molecules {
		carbon := 0
		for _, a := range m.Atoms {
			if a.Sign == "C" {
				carbon++
			}
		}
		if want := map[string]int{"theobromine": 7, "caffeine": 8}[m.ID]; want != 0 && carbon != want {
			t.Errorf("%s has %d atoms of carbon", m.ID, carbon)
		}
	}
}

// FR-061, FR-062, FR-063: caffeine in cocoa powder table by table, from 72 to 314; one sample says so.
func TestFiguresByFood(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Theobromine, "differ")), "230", "78", "72", "150", "314", "not of your own bar")
	said := ""
	for _, f := range testkit.Held().Figures {
		said += page(t, leaves.At(application.Theobromine, "food", f.ID)).Says()
	}
	for _, w := range []string{"1 sample |", "not given", "2 samples"} {
		if !strings.Contains(said+" |", w) {
			t.Errorf("no food says %q", w)
		}
	}
	for _, view := range []string{"figures", "bars", "studies"} {
		for _, p := range every(t, at(application.Theobromine, view)) {
			if view == "bars" {
				holds(t, p, "not of your own bar")
			}
		}
	}
}
