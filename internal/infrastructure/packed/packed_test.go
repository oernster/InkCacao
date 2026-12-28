package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{
		"place": 71, "country": 62, "species": 41, "sweet": 41, "study": 33, "custom": 32, "law": 32, "drink": 27, "molecule": 18, "kind": 16, "part": 15, "principle": 15, "step": 13,
		"machine": 13, "pest": 12, "product": 12, "cluster": 10, "tool": 10, "protected": 9, "variety": 6, "fault": 6, "form": 6, "technique": 5, "oldname": 4, "genus": 1,
	} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 119}, "people": {len(a.People.All()), 29}, "recipes": {len(a.Recipes.All()), 103}, "patents": {len(a.Patents.All()), 31}, "photographs": {len(a.Gallery.All()), 208},
		"lands": {len(h.Lands.All()), 62}, "places on the map": {len(h.Dots), 66}, "molecules": {len(h.Molecules), 18},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range a.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

const world = `{"Code": "World", "Name": "World"}`

// folder is a whole set of lists, with only the world in them and some files in the place of their own.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append([]string{PlacesFile, SpeciesFile, LawsFile, FiguresFile, TablesFile, MoleculesFile}, compendium.Lists...) {
		put(f, "[]")
	}
	put(LandsFile, "["+world+"]")
	put(MeasuredFile, "{}")
	for name, body := range files {
		put(name, body)
	}
	return in
}

// land is a list of the world and of one land with some fields.
func land(fields string) map[string]string {
	return map[string]string{LandsFile: "[" + world + `, {"Code": "GH", "Name": "Ghana", ` + fields + `}]`}
}

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(nil)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for what, files := range map[string]map[string]string{
		"no data":                      {LawsFile: "{"},
		"a misspelt field":             {SpeciesFile: `[{"Nmae": "a"}]`},
		"a thing with no name":         {compendium.ThingsFile: `[{"ID": "a", "Sort": "sweet"}]`},
		"no world":                     {LandsFile: "[]"},
		"a year without its flag":      land(`"Harvest": {"Years": [2000], "Values": [1]}`),
		"a land that sees nothing":     land(`"See": ["custom/none"]`),
		"a place there is not":         {PlacesFile: `[{"ID": "a", "Code": "GH"}]`},
		"a place in no country":        {compendium.ThingsFile: `[{"ID": "a", "Name": "A", "Sort": "place"}]`, PlacesFile: `[{"ID": "a", "Code": "QQ"}]`},
		"a species there is not":       {SpeciesFile: `[{"ID": "a"}]`},
		"a law there is not":           {LawsFile: `[{"ID": "a"}]`},
		"a molecule not drawn":         {compendium.ThingsFile: `[{"ID": "a", "Name": "A", "Sort": "molecule"}]`},
		"a heap of no study":           {MeasuredFile: `{"Runs": [{"ID": "a", "Study": "b"}]}`},
		"a table of no study":          {TablesFile: `[{"ID": "a", "Study": "b"}]`},
		"a row longer than its header": {compendium.ThingsFile: `[{"ID": "b", "Name": "B", "Sort": "study"}]`, TablesFile: `[{"ID": "a", "Study": "b", "Heads": ["c"], "Rows": [["d", "e"]]}]`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}
