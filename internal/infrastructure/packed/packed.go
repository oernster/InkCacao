// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packcacao holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"

	"inkcacao/internal/application"
	"inkcacao/internal/domain/lands"
	"inkcacao/internal/domain/measured"
)

// The lists that are this app's own.
const (
	LandsFile     = "lands.json"
	PlacesFile    = "places.json"
	SpeciesFile   = "species.json"
	LawsFile      = "laws.json"
	FiguresFile   = "figures.json"
	MeasuredFile  = "measured.json"
	TablesFile    = "tables.json"
	MoleculesFile = "molecules.json"
)

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	var h application.Held
	var of []*lands.Land
	h.Sets = &measured.Sets{}
	for name, into := range map[string]any{
		LandsFile: &of, PlacesFile: &h.Dots, SpeciesFile: &h.Ranges, LawsFile: &h.Laws, FiguresFile: &h.Figures, MeasuredFile: h.Sets, TablesFile: &h.Tables, MoleculesFile: &h.Molecules,
	} {
		if err := compendium.File(in, name, into); err != nil {
			return h, err
		}
	}
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines, h.Lands = outlines.Apart(), lands.New(of)
	return h, faults(h, of)
}

// faults are what the app's own lists name that is nowhere.
func faults(h application.Held, of []*lands.Land) error {
	var wrong []error
	unless := func(right bool, words string, args ...any) {
		if !right {
			wrong = append(wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
		}
	}
	unless(h.Lands.World() != nil, "no row of the whole world")
	has := func(sort, id, who string) { unless(h.Almanac.Of(sort).One(id) != nil, "%s: no %s %q", who, sort, id) }
	for _, l := range of {
		if s := l.Harvest; s != nil {
			unless(s.Holds(), "%s: a harvest of %d years has %d figures and %d letters", l.Name, len(s.Years), len(s.Values), len(s.Flags))
		}
		for _, ref := range l.See {
			unless(h.Almanac.Has(ref), "%s: no %q", l.Name, ref)
		}
	}
	for _, d := range h.Dots {
		has("place", d.ID, "places")
		unless(h.Outlines.Land(d.Code) != nil, "%s: no outline of %q", d.ID, d.Code)
	}
	for _, r := range h.Ranges {
		has("species", r.ID, "species")
	}
	for _, l := range h.Laws {
		has("law", l.ID, "laws")
	}
	drawn := map[string]bool{}
	for _, m := range h.Molecules {
		drawn[m.ID] = true
	}
	for _, t := range h.Almanac.Things {
		unless(t.Sort != "molecule" || drawn[t.ID], "the molecule %q is not drawn", t.ID)
	}
	for _, r := range h.Sets.Runs {
		has("study", r.Study, r.ID)
	}
	for _, t := range h.Tables {
		has("study", t.Study, t.ID)
		for _, row := range t.Rows {
			unless(len(row) == len(t.Heads), "%s: a row of %d cells under %d heads", t.ID, len(row), len(t.Heads))
		}
	}
	return errors.Join(wrong...)
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of the drawings that stand outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	return out
}
