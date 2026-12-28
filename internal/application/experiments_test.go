package application_test

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/kitchen"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"inkcacao/internal/application"
	"inkcacao/internal/domain/flow"
	"inkcacao/internal/domain/measured"
	"inkcacao/internal/domain/mixed"
	"inkcacao/testkit"
)

func to(dial string, at int) leaves.Preset { return leaves.Preset{Dial: dial, To: at} }

// FR-080, FR-081: six experiments, each with a way back to its first settings; no dial leaves its limits.
func TestTheExperiments(t *testing.T) {
	t.Parallel()
	var views []string
	for _, a := range page(t, at(application.Laboratory, "")).Acts {
		if a.Link.View != "" && a.Link.View != "times" && !slices.Contains(views, a.Link.View) {
			views = append(views, a.Link.View)
		}
	}
	if len(views) != 6 {
		t.Errorf("the experiments are %v", views)
	}
	for _, v := range views {
		p := page(t, at(application.Laboratory, v))
		holds(t, p, "Worked out", "Worked out on the tablet.")
		if !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Resets }) {
			t.Errorf("%s has no Reset", v)
		}
	}
	rack := testkit.Book().Rack()
	for dial, d := range rack {
		for _, to := range []int{d.Least - 1, d.Most + 1} {
			if now := rack.At(rack.With(dials.Set{}, dial, to), dial); now < d.Least || now > d.Most {
				t.Errorf("%s goes to %d", dial, now)
			}
		}
	}
	holds(t, page(t, at(application.Laboratory, "scaler")), "1 g to 10,000 g")
	holds(t, page(t, at(application.Laboratory, "ganache")), "1 to 1 to 4 to 1")
	holds(t, page(t, at(application.Laboratory, "amount")), "1 g to 500 g")
}

// FR-082 to FR-088: the worked examples of the requirements.
func TestTheWorkedExamples(t *testing.T) {
	t.Parallel()
	lab := func(view string, puts ...leaves.Preset) string {
		return page(t, at(application.Laboratory, view), puts...).Says()
	}
	for _, c := range []struct {
		said string
		want []string
	}{
		{lab("scaler"), []string{"Dark, 70 to 85%", "Cream, 36% fat", "200 g", "100 g", "750 g", "500 g", "250 g", "2.5 times over", "Time and temperature do not grow"}},
		{lab("times"), []string{"1½ times over", "12 oz (340.5 g)"}},
		{lab("mix"), []string{"the rest", "not known", "%"}},
		{lab("percentage"), []string{"70%", "follows the law of its country"}},
		{lab("percentage", to("percent.mass", 0), to("percent.butter", 0), to("percent.sugar", 0)), []string{"No percentage is given"}},
		{lab("ganache"), []string{"300 g", "150 g"}},
		{lab("ganache", to("ganache.by", 1), to("ganache.chocolate", 200)), []string{"In all", "300 g", "100 g"}},
		{lab("ganache", to("ganache.by", 1), to("ganache.ratio", 40)), []string{"4 to 1", "75 g"}},
		{lab("ganache", to("ganache.by", 2), to("ganache.cream", 200)), []string{"600 g", "400 g"}},
		{lab("ganache", to("ganache.by", 2), to("ganache.ratio", 10)), []string{"1 to 1", "150 g"}},
		{lab("ganache", to("ganache.ratio", 40)), []string{"360 g", "90 g"}},
		{lab("amount"), []string{"2 samples", "710 to 940 mg", "201 mg", "20 mg", "It says nothing of how much to eat."}},
		{lab("temperature"), []string{"45 °C", "318.15 K", "113 °F", "−273.15 °C to 300 °C"}},
		{lab("piece"), []string{"(showing)"}},
	} {
		for _, w := range c.want {
			if !strings.Contains(c.said, w) {
				t.Errorf("%q is not in: %.700s", w, c.said)
			}
		}
	}
	for _, never := range []string{"keeps for", "days in the fridge", "shelf"} {
		if strings.Contains(lab("ganache"), never) {
			t.Errorf("the ganache says %q", never)
		}
	}
	if got, made := kitchen.Made("2 cups", kitchen.Batches[1]); got != "3 cups" || !made {
		t.Errorf("2 cups 1½ times over are %q", got)
	}
	for i := range testkit.Held().Figures {
		if d := testkit.Book().Rack()["amount.food"]; i <= d.Most {
			page(t, at(application.Laboratory, "amount"), to("amount.food", i))
		}
	}
}

// FR-009: a setting stays while other pages are looked at.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	kept := &commonkit.Kept[dials.Set]{}
	desk := leafkit.Desk(testkit.Book(), kept)
	for _, a := range []leaves.Act{leaves.To(at(application.Laboratory, "ganache")), leaves.Put(to("ganache.by", 2), to("ganache.cream", 200)), leaves.To(at(application.Drinks, "")), leaves.To(at(application.Laboratory, "ganache"))} {
		desk.Do(a)
	}
	if now := testkit.Book().Rack().At(kept.State, "ganache.cream"); now != 200 {
		t.Errorf("the cream is %d", now)
	}
}

// FR-083: the shares of a mix, the rest and what is not known among them, make 100%.
func TestTheSharesMakeAWhole(t *testing.T) {
	t.Parallel()
	of, _ := testkit.Book().Leaf(at(application.Laboratory, "mix"), nil)
	sum := 0.0
	for _, block := range of.Tall {
		if key, is := block.(leaves.Key); is {
			for _, row := range key.Rows {
				share, err := strconv.ParseFloat(strings.TrimSuffix(row.End, "%"), 64)
				if err != nil {
					t.Fatal(err)
				}
				sum += share
			}
		}
	}
	if math.Abs(sum-100) > .05 { // each is shown to four digits
		t.Errorf("they make %v%%", sum)
	}
}

// NFR-ACCURATE-002: every case that was worked out in two ways apart from the app.
func TestTheReferenceCases(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/calculators.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Tool, Unit string
		Given      map[string]any
		Result     float64
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	const near = 1e-9
	checked := 0
	for i, c := range cases {
		of := func(name string) float64 {
			if c.Given[name] == nil {
				return 0
			}
			v, err := strconv.ParseFloat(c.Given[name].(string), 64)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		var got float64
		switch c.Tool {
		case "scaler":
			got = kitchen.Scaled([]float64{of("amount_g"), of("old_batch_g") - of("amount_g")}, of("new_batch_g"))[0]
		case "cocoa percentage": // what is neither of the bean nor milk counts as sugar does
			got, _ = mixed.Bar{Mass: of("cocoa mass"), Butter: of("cocoa butter"), Milk: of("milk powder"), Sugar: of("sugar") + of("lecithin") + of("PGPR") + of("vanillin")}.Cocoa()
		case "ganache":
			made := mixed.Whole(of("chocolate_parts")/of("cream_parts"), of("batch_g"))
			got = made.Cream
			if strings.HasSuffix(c.Unit, "chocolate") {
				got = made.Chocolate
			}
		case "caffeine and theobromine":
			got = measured.Within(of("mg_per_100g"), of("portion_g"))
		case "temperature":
			got = kitchen.Kelvin(of("celsius"))
			if c.Unit == "°F" {
				got = kitchen.Fahrenheit(of("celsius"))
			}
		case "Casson":
			got, _ = flow.Fit{Casson: [2]float64{of("yield_pa"), of("viscosity_pa_s")}}.Stress(flow.Casson, of("per_second"))
		default:
			continue // the cost of a batch is of a later release
		}
		checked++
		if math.Abs(got-c.Result) > near*math.Abs(c.Result) {
			t.Errorf("case %d, %s: %v, not %v", i+1, c.Tool, got, c.Result)
		}
	}
	if checked != 44 {
		t.Errorf("%d cases were checked", checked)
	}
}
