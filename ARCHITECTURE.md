# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `cmd/packcacao` against the sources themselves; `TestAGoodListPasses` in it |
| I-11 | Whatever names another thing names one that is there | `TestBadDataIsRefused` in `internal/infrastructure/packed` |
| I-12 | The sums of the laboratory and the drawings of the machines hold | `TestTheReferenceCases` in `internal/application`; `TestCocoaPercentage` in `internal/domain/mixed`; `TestNoPartLiesOverAnother` in `internal/domain/machines` |
| I-13 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packcacao` |
| I-14 | What the reader writes down is kept until the reader deletes it; what cannot be saved stays on the page and is said to be unsaved | the shared `application/diary` tests (`TestDeleting`, `TestASaveThatFails`); `TestEntriesAfterARestart` in the shared `infrastructure/records` |

## 2. Layers

```
internal/domain/
  flow                      how chocolate flows: three equations, each with its own yield stress
  lands                     the countries with their harvests, their places and their moments
  machines                  the machines cut open: their parts and what moves at each stage
  measured                  the sets of measured figures: heaps, forms, fats, aroma, bars
  mixed                     cocoa percentage; a ganache from a ratio or from a mass
internal/application        what the app does: Book (the page behind every link and every word it shows), with
                            files for each subject
internal/infrastructure/
  packed                    the data and photographs built in, read and held to itself
internal/ui/
  look                      what the app hands to the shared painters: its size, what About says of its sources
  shot                      one of each kind of screen in both layouts
cmd/inkcacao                the composition root
cmd/packcacao               holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn, no way that leads nowhere
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packcacao` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Read` refuses data that points at something InkCacao does not hold. The outlines of the
countries are the shared module's.

### 3.2 A page is data

InkCacao draws nothing itself. `application.Book` answers a `leaves.Leaf` for each place in the app: a title,
what stands behind the page, its credit, its blocks for each layout and the ways that lead on. The shared `ui/leaf`
measures the blocks, shares the room between them and draws them. What does not fit, a letter the fonts lack and a
word cut short are all told by the painter, so `tests/fit` can hold every page to its place.

### 3.3 A subject

`application/rooms.go` names the subjects; `book.go` sends a link to the subject it belongs to; `front.go` holds the front
page and what has its turn on it. The pages of a thing, a list, a moment, a person, a patent, a recipe and an experiment are those of the
shared `application/compendium`; the files of `application` add the pages that only InkCacao has, such as `crystals.go`,
`mechanisms.go` and `law.go`.

### 3.4 My chocolate

What the reader writes down is a `record.Entry` of the shared module: a kind, a number never given again and its fields. `application/mine.go`
says which kinds InkCacao keeps, a tasting, a recipe and a batch, with the fields of each; the shared `application/diary` writes, changes,
deletes and copies them. `tasting.go`, `blind.go`, `batches.go`, `together.go` and `wherefrom.go` lay out the pages that only InkCacao has.
A tap that changes an entry is a `leaves.Write`; one that only leads on is a `leaves.To`, so the walk through every page changes nothing.

### 3.5 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. An act on a page is a link to another place, a setting changed or both; no subject has code of its own for a tap.

### 3.6 What is kept

| File | Holds |
|---|---|
| `~/.config/inkcacao/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkcacao/experiments.json` | the settings of the experiments |
| `~/.config/inkcacao/notes/` | one file for each thing written about |
| `~/.cache/inkcacao/articles/` | one file an article, with an index |
| `~/.cache/inkcacao/pictures/` | each picture as fetched |
| `~/.config/inkcacao/journal.json` | the reader's own entries, handwriting included |
| `~/inkcacao-journal/` | a folder for each day's copy: `entries.json`, `tastings.csv`, `recipes.csv` and `batches.csv` |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and what has its turn on it |
| `domain/almanac`, `infrastructure/compendium`, `application/compendium` | things, moments, people, patents, recipes, warnings and food tables: held, read, held to their sources and shown |
| `domain/kitchen`, `domain/dials` | amounts made more or less, what a mix holds, temperatures; the settings of an experiment |
| `application/leaves`, `ui/leaf` | pages as data; the one painter of them; the desk over them |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `domain/record`, `domain/hand`, `application/diary`, `infrastructure/records`, `infrastructure/strokes` | the reader's own entries: what one holds, its handwriting, its pages, its file and its copies |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop` | bookmarks, notes, moves, the head and foot of a page, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/leafkit`, `testkit/atlaskit`, `archtest` | golden images, the walk through every tap, the fake screen, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| A page | data, laid out by one painter | a layout and a painter for each page | sixty kinds of page in two layouts would be a hundred and twenty pieces of drawing to keep in step |
| Criollo, Forastero, Trinitario | old trade names beside the ten clusters | the names as kinds of tree | the study of 2008 found groups that do not match them |
| A curve of tempering | a drawing marked Schematic with the temperatures of a named source | a curve that looks measured | no free measured curve was found |
| Yield stress | each equation's own value | one number | the same chocolate has another value by another equation |
| Theobromine by product | one chart for each study or table | one table of all | their bases differ: chocolate as sold, dry beans, beans without fat |
| What is in a food | one table at a time | two side by side | they count sugars and fibre in different ways |
| A machine | drawn in stages from what its sources say, not to scale | a photograph alone | a photograph does not show what happens inside |
| The law | its own words with the day it was read | a summary | a summary of a law is a claim about it |
| A maker of today | none has a page | a list of brands | the app helps nobody to sell |
| The counts on the front page | counted from the data | written down | a chocolate added would make them wrong |
| What has no photograph | a page laid out without one | an empty box or a picture of something else | a picture of something else is a wrong statement |
| The settings of the experiments | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |
| A batch | keeps the recipe as it was on the day | a link to the recipe | the recipe can change afterwards |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
