# InkCacao: Requirements

Written on 2026-12-28 from the user's plan of the same day. No page is built before its drawings are approved.

## 1. Introduction

### 1.1 Purpose

From the cacao tree to the chocolate bar, for the reMarkable Paper Pro. It lets the reader go from a country that harvests
cacao to the tree, to the heap where the beans ferment, through the machines to the bar, the drink and the filled chocolate.
It shows why cocoa butter sets in six forms and what that does to a bar. It tells what has been measured of theobromine and
caffeine and in how many samples. A small laboratory lets the reader work the figures. Each statement says who makes it.
Everything but the full articles is built in, so that part needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | World, Plant, Pod to bar, Chocolate, Drinks, Crystals, Science, Theobromine, Workshop with its recipes, History, Laboratory (recipe scaler, make-up of a mix, cocoa percentage, ganache, amount of theobromine and caffeine, temperature), handwritten notes, a chocolate of the day |
| 2 | 1.1.0 | My chocolate: tastings, blind tastings, the reader's own recipes and batches, what a batch cost, comparing, a passport; a copy of it all out and in |

Won't this time:

- Newer figures by download: newer figures come with a new version of the app.
- Trade routes and climate zones as layers of the map: no free data was found that a page could name as its source.
- Prices of cacao through time: the same question as InkBrew's coffee prices (its Q-2) is still open.
- A list of what was read lately: Bookmarks serve that.
- Links to InkBrew or InkFudge: neither of them has to be there.

Out of scope (decided, not deferred):

- What to buy, where to buy it, what it costs in a shop, investing or trading.
- Pages about makers of today; a maker enters through history alone. Verdicts on a brand, a farm or a label.
- Advice on health, on how much to eat or on theobromine and caffeine; a tally of what the reader ate.
- How long a chocolate or a filling keeps, unless a food safety authority says it.
- Saying that anything is free of an allergen.
- Predicting a crystal, a set, a flow or a shine.
- The flavour wheels and sensory standards of others.
- Text written or summarised by AI.
- Animation, sound, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named study or table published), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Species | A species of *Theobroma* that Kew accepts. Cacao is *Theobroma cacao* |
| Cluster | One of the ten genetic groups that a study of 2008 found in cacao |
| Old name | Criollo, Forastero or Trinitario: a trade name older than the clusters, which does not match them |
| Harvest | Cacao beans grown in a country in a year, in tonnes, as FAO gives it |
| Flag | FAO's word for where one figure comes from: official, estimated, worked out by FAO, from another body or missing |
| Mass | Ground cacao nibs, also called liquor; it holds no alcohol |
| Cocoa butter | The fat of the cacao bean |
| Form | One of the six ways cocoa butter packs into crystals, numbered I to VI |
| Tempering | Warming and cooling chocolate so that it sets mostly in form V |
| Bloom | A pale film on chocolate, of fat or of sugar |
| Yield stress | How hard chocolate has to be pushed before it flows at all; its value depends on the equation used |
| Cocoa percentage | The share of a mix that comes from the cacao bean. On a label it is a matter of law |
| Recipe | Amounts and steps as one source gives them |
| Measurement | One value a study or a food table printed, with its unit, its basis and its conditions |
| Basis | What a value is counted against: chocolate as sold, dry beans, beans without their fat |
| Study | One published paper or one food table |
| Moment | One dated event, each with its sort |
| Custom | A way of making and sharing cacao that belongs to a people or a place |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Kew, World Checklist of Vascular Plants, version 16
- FAO, FAOSTAT, crops and livestock products
- Motamayor and others, 2008, the ten clusters of cacao
- InkBrew: REQUIREMENTS.md, the nearest app in shape; its pages for World, History, studies, recipes and the laboratory move to
  the shared code for this app
- InkFromage: REQUIREMENTS.md (tastings, passport)
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A bar from the corner shop is as welcome as one from a single farm.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in
RGB565, taps in surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within
seconds of the last touch and every program on it stands still until it wakes; the shared `awake` package holds it awake
while a program asks.

The sources, measured on a computer on 2026-12-28:

| Source | What it gives | Measured |
|---|---|---|
| Kew | Species, where each is native and where it was taken | 41 accepted species of *Theobroma*, 13 of them published in 2023 or later |
| Wikipedia, open papers | The plant, clusters, relatives, pests | 151 sentences; only three of the ten clusters have a free sentence of their own |
| FAOSTAT | Harvest, area and yield; trade is not built into 1.0.0 | 1961 to 2024; 57 countries with a harvest in 2024, of which 20 figures are official. Côte d'Ivoire passed Ghana in 1977 |
| Wikipedia, registers of protected names | Growing places | 71 places in 31 countries, 66 with a position; 8 protected names |
| Wikipedia, old books, patents of the United States and two of the United Kingdom | History | 119 moments, 29 people, 32 customs and drinks, 31 patents, 8 of them with a drawing that may be shown |
| Wikipedia, Wikibooks, old cookery books | Chocolate, products, drinks, tools, machines, techniques, faults | 144 things, 98 of them with a photograph; 94 recipes and 11 proportions; 32 legal definitions; 12 machines and tools whose working can be drawn |
| Open papers | Crystals, flow, fermentation, roasting, aroma | 68 values of the six forms; 50 sets of flow figures for five chocolates; 36 series of fermentation; 28 aroma compounds in five beans |
| Eight national food tables, open papers | Theobromine, caffeine, composition | 233 figures from food tables, 28 rows from papers; 319 foods |

No free measured curve of tempering against time was found; nor one of roasting. Four sources give four sets of temperatures for
tempering. No free photograph was found of a cocoa press, a roller refiner, a tempering machine or sugar bloom. No food table gives cocoa solids as a figure of
their own. Of the food tables read, only the American one has theobromine of its own; the Canadian one copies it. The
taming of cacao is widely given as 3,600 years ago; the paper behind that number gives 2,481 to 13,806 years.

The counts are those of the research. Built into 1.0.0: 71 places, 62 countries, 41 species, 41 sweets, 33 studies, 32 customs,
32 legal definitions, 27 drinks, 18 molecules, 16 kinds, 15 parts of the plant, 15 principles, 13 steps, 13 machines, 12 pests and
diseases, 12 products, 10 clusters, 10 tools, 9 protected names, 6 varieties, 6 faults, 6 forms, 5 techniques, 4 old names and the
genus; 119 moments, 29 people, 31 patents, 103 recipes and 208 photographs.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkCacao"; its folder is
  `/home/root/xovi/exthome/appload/inkcacao`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a
  piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the
  sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one
  another.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The pages InkBrew built for World, History, studies, recipes and the laboratory can move to the shared code without changing how InkBrew looks | InkBrew's golden images | Before the first page of InkCacao is built |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkCacao shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows eleven tiles; 1.1.0 shows twelve, My chocolate among them.

**FR-002 Label of a page** (Must, phase 1)
InkCacao shall show on every subject's page the word Sources, Measured, Worked out or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkCacao shall name on every subject's page the source of its figures, words and pictures with their licence; a photograph
also names its maker.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkCacao shall show the subject's sources, their versions and
licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkCacao shall write "not known" in its place.
Acceptance: the harvest of Nicaragua for 2024 shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkCacao shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes
it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkCacao shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkCacao shall draw whatever is showing again in the landscape layout for codes 1 and 2
and in the portrait layout for codes 0 and 3, keeping the choices, the stage, the settings of an experiment and an
article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkCacao starts, it shall show the front page. When the reader taps a tile, InkCacao shall show the page that subject
opens on. Until it is closed, the choices made and the settings of each experiment stay as they were left.
Acceptance: set the cream to 200 g, go to the front page, open the experiment: it is still 200.

**FR-010 Corner menu** (Must, phase 1)
InkCacao shall offer in the shared corner menu, which opens over the page showing: Back, About these figures, About,
Licence and Close InkCacao.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkCacao shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is
recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkCacao shall show the Wikipedia article of what is showing in the shared reader
(its credits at the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkCacao shall say on the page whether Wi-Fi is needed, Wikipedia is
busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkCacao shall list what matches: a word of a name starting with them,
another name it goes by or its name in its own language. Accents count for nothing.
Acceptance: "nib" lists the nibs; "liquor" lists cocoa mass; "gianduia" lists gianduja.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkCacao shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkCacao shall open the shared notebook for it; everything written
is listed from Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on a recipe is there after a restart; the list of drinks has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkCacao shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkCacao shall show everything in English but proper names. A chocolate, a drink or a custom may also show its name in its own language beside the English one.
Acceptance: everything listed has an English name; no picture's own words are in another language but a maker's name.

**FR-019 Chocolate of the day** (Must, phase 1)
InkCacao shall show on the front page one chocolate, drink, plant, tool or custom that has a photograph. It shall be the same one
all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same one on every start; none comes twice before each has come once.

**FR-020 No picture held** (Must, phase 1)
If no free photograph or drawing of a thing is held, then InkCacao shall lay the page out without a place for one.
Acceptance: a test finds no empty box on any page.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no recipe, mechanism, measurement or article, then InkCacao shall show no button for it.
Acceptance: a test finds something behind every button of every page.

### 3.2 Phase 1: World

**FR-022 The map of harvests** (Must)
World shall open on a map of the world with each country that harvested cacao in the chosen year filled in one of five
steps, told apart by hue and by pattern, with the key on the page; it shall show the year and the world's harvest. A tap on a
country opens it.
Acceptance: Côte d'Ivoire stands in the highest step for 2024; the key names all five steps and "not known".

**FR-023 Another year** (Must)
When the reader steps the year, InkCacao shall draw the map of that year, from 1961 to the last year held.
Acceptance: Ghana leads in 1976; Côte d'Ivoire leads in 1977.

**FR-024 The countries as a list** (Must)
InkCacao shall list the countries of the chosen year with harvest, area and yield, sorted by any of the three or by name,
each figure with its flag's word where it is not official.
Acceptance: 37 of the 57 figures of 2024 carry such a word.

**FR-025 One country** (Must)
InkCacao shall show for a country its map with its growing places numbered and named in a key, its harvest through time as
a chart, its words and its moments and customs, each of which a tap opens.
Acceptance: every number on every map has its name on the same page at every zoom.

**FR-026 Grown is not made** (Must)
InkCacao shall say on the page of a country that the map shows where cacao is grown, not where chocolate is made.
Acceptance: inspection of the golden images.

**FR-027 Never added up twice** (Must)
InkCacao shall never add FAO's several rows for one country.
Acceptance: the world's harvest equals FAO's own row.

### 3.3 Phase 1: Plant

**FR-030 The plant** (Must)
Plant shall open on five groups: the parts of the plant, the ten clusters, the old names with the varieties, the relatives,
pests and diseases; each with a photograph and its number.
Acceptance: the numbers equal those a test counts in the data.

**FR-031 A pod cut through** (Must)
InkCacao shall show a pod cut through, marked Schematic, with husk, pulp, bean, shell and nib numbered and named; a tap on a
part opens it.
Acceptance: each of the five is reached.

**FR-032 Ten clusters, three old names** (Must)
InkCacao shall show the ten clusters on one page with their study and shall show the old names as history, saying which of
them match a cluster.
Acceptance: only Criollo is on both; no page calls Forastero or Trinitario a cluster.

**FR-033 Where sources differ** (Must)
Where two sources say different things, InkCacao shall show both, each with its source.
Acceptance: the taming of cacao shows its interval of 2,481 to 13,806 years beside the number usually given.

**FR-034 The relatives** (Must)
InkCacao shall list the species of *Theobroma* with where each is native as a map, its authors and its words where a source has any.
Acceptance: the list says that Kew accepts 41.

### 3.4 Phase 1: Pod to bar

**FR-035 The steps** (Must)
Pod to bar shall open on the steps in order in two rows, on the farm and in the factory, from opening the pod to moulding; a tap opens
one.
Acceptance: each step of the data opens its page; fermenting stands before drying.

**FR-036 One step** (Must)
InkCacao shall show for a step its photograph where one is held, its words, its machines and tools and what was measured of it.
Acceptance: fermenting leads to the heaps of Ghana; pressing leads to the cocoa press.

**FR-037 Days in the heap** (Must)
InkCacao shall chart a measured fermentation, the warmth of the heap and the acidity of the bean against days, points
joined by a dashed line that says it is not measured.
Acceptance: the points equal the paper's table.

**FR-038 No one right way** (Must)
InkCacao shall write on every page of measured fermenting, drying or roasting that the figures are of that study's beans and
that no one schedule suits all cacao.
Acceptance: inspection of the golden images.

**FR-039 Stage by stage** (Must)
InkCacao shall show the machines and tools it holds a mechanism for cut open and marked Schematic, their parts numbered and
named, one stage at a time, with bean, mass, butter, powder and air told apart by hue and by pattern; two arrows step on and back.
Acceptance: a test finds a name for every number and no part lying over another.

**FR-040 Drawn to explain** (Must)
InkCacao shall write on each such page that the drawing is not to scale and is of no one maker's machine.
Acceptance: inspection of the golden images.

### 3.5 Phase 1: Chocolate and Drinks

**FR-042 The kinds** (Must)
Chocolate shall show its entries in four groups: kinds of chocolate, what comes from the bean, sweets made of it, what is not
chocolate by law; each with a photograph where one is held.
Acceptance: each entry stands in one group; compound coating stands in the last.

**FR-043 One kind** (Must)
InkCacao shall show for an entry its photograph, its words, where it is from where a source says so, what the law calls it, its
recipes, its composition and its moments, each of which a tap opens where it is held.
Acceptance: milk chocolate leads to its legal definitions and to Daniel Peter.

**FR-044 What the law calls chocolate** (Must)
InkCacao shall show the least shares of cocoa and milk that a law asks for, one row for each law that is held, in the law's own
words and on its own scale; it shall never merge two laws into one figure. It shall say that the American measure of chocolate liquor is
not the European one of cocoa solids.
Acceptance: England, the European Union and the United States each have a row where they define the kind.

**FR-045 What is in it** (Must)
InkCacao shall draw fat, sugars, protein and the rest of a food as one bar with the name of its food table; what the table does
not give is drawn as "not given". It shall say that a cocoa percentage alone tells neither sweetness nor quality.
Acceptance: the parts of each bar add up to 100 g or show the gap.

**FR-046 The drinks** (Must)
Drinks shall show the drinks and customs of cacao in two groups, old and new, hot and cold, each with its English name, its own
name, its country and its words.
Acceptance: each is reached from its country and from Drinks.

### 3.6 Phase 1: Crystals

**FR-050 Six forms** (Must)
Crystals shall open on one line of temperature with the melting point of each of the six forms as each source gives it, a mark
for each source, the forms told apart by number and by pattern.
Acceptance: form V shows the marks of four sources on a bar from 30 to 34.5 °C; a value quoted at second hand says so.

**FR-051 Melting is not working** (Must)
InkCacao shall show the working temperatures of chocolates apart from the melting points of cocoa butter and say why they differ.
Acceptance: no chart gives the two one name.

**FR-052 Tempering, step by step** (Must)
InkCacao shall show tempering as a drawing of temperature against time marked Schematic, with the temperatures of one named source
at melting, cooling and working; the reader may choose the chocolate.
Acceptance: the page says "drawn to explain; no measured curve was found".

**FR-053 Bloom** (Must)
InkCacao shall tell bloom of fat and bloom of sugar apart, with a photograph of a sound piece beside a bloomed one and the crystals under
a microscope with their bar of 50 µm.
Acceptance: the bar is drawn at its true length at the size shown.

**FR-054 The fat itself** (Must)
InkCacao shall chart the triglycerides and the fatty acids of cocoa butter, one sample at a time with its source.
Acceptance: no chart holds two papers' values as one sample.

### 3.7 Phase 1: Science

**FR-056 The principles** (Must)
Science shall list the principles in seven groups: what is in the bean, fermenting, roasting, flow, taste and aroma, the bar in the
mouth, keeping; each has one short line under its name.
Acceptance: each principle stands in one group; no sentence speaks of illness, medicines or how much is safe.

**FR-057 One principle** (Must)
InkCacao shall show a principle's words, its formula where it has one with each letter explained and a drawing marked Schematic where
one is made; it leads to the experiment that shows it.
Acceptance: the page on the cocoa percentage leads to that experiment.

**FR-058 How chocolate flows** (Must)
InkCacao shall chart one of five measured chocolates at a chosen warmth, stress against shear, with the three equations laid over
one another and the yield stress each gives; it shall draw nothing outside the range that was measured.
Acceptance: one dark chocolate at 40 °C gives 27.73, 20.29 and 8.695 Pa; no line goes below 1 or above 500 per second.

**FR-059 What it smells of** (Must)
InkCacao shall list aroma compounds with the words used for them and chart how far each lies above the least a nose can tell, for a
chosen bean.
Acceptance: the figures equal the paper's.

### 3.8 Phase 1: Theobromine

**FR-060 Two molecules** (Must)
Theobromine shall open on the molecules of theobromine and caffeine side by side, drawn from recorded positions of their atoms, with
formula and molar mass; it shall mark the one methyl group in which they differ.
Acceptance: 7 carbon atoms in the one, 8 in the other.

**FR-061 One study, one chart** (Must)
InkCacao shall chart the values of one study or food table with one basis as bars in its own unit, with the spread where it is
printed and the number of samples; no chart holds values of two studies or two bases.
Acceptance: cocoa powder's caffeine is shown source by source, from 72 to 314 mg/100 g.

**FR-062 One value** (Must)
InkCacao shall show for a value all that its source gives; what is missing reads "not given".
Acceptance: a value from one sample says "1 sample".

**FR-063 Not in every bar** (Must)
InkCacao shall write on every page of measurements that the values are of that study's samples, not of the reader's bar.
Acceptance: inspection of the golden images.

### 3.9 Phase 1: Workshop

**FR-065 The workshop** (Must)
Workshop shall open on four doors: techniques, tools, recipes, when it goes wrong.
Acceptance: the numbers on the doors equal those a test counts in the data.

**FR-066 The recipes** (Must)
InkCacao shall list the recipes by kind with their source and year; what a source does not give is left as "not given".
Acceptance: every recipe of the data with no caution is in the list once.

**FR-067 One recipe** (Must)
InkCacao shall show a recipe's amounts as printed, its words and its source; it leads to the recipe scaler with its amounts
filled in.
Acceptance: a recipe in cups shows cups; the scaler offers it by batches, never by mass.

**FR-068 Food that spoils** (Must; the failure path of FR-066)
If a recipe holds raw egg (or cream or milk kept warm), then InkCacao shall show the words of a food safety authority on its page; if
none is held for that danger, then InkCacao shall leave the recipe out.
Acceptance: a test finds the words beside every such recipe.

**FR-069 When it goes wrong** (Must)
InkCacao shall show for a fault its photograph where one is held, its words and what its sources name as possible causes; it shall
say "may be" and never name one cause as certain.
Acceptance: a dull bar leads to Crystals.

**FR-070 Hot syrup** (Must)
Where a recipe boils sugar, InkCacao shall show the words of a health authority on burns on the recipe's page.
Acceptance: a test finds them beside every such recipe.

### 3.10 Phase 1: History

**FR-071 Through time** (Must)
History shall open on the moments in order, each with its date as its source writes it, its sort and its place, below one line of
time for each part of the world; the reader may choose a part of the world or a sort. Marks with no room beside one another
are drawn as one with their number.
Acceptance: the oldest residues stand at about 3300 BCE; "about" is written where the source writes it.

**FR-072 One moment** (Must)
InkCacao shall show a moment's date, place, sort, words and source; it leads to the thing, the people and the country it is about. A
contested claim says that it is contested and by whom.
Acceptance: 27 moments carry that word.

**FR-073 Slavery, forced labour, children and land** (Must)
InkCacao shall show moments of slavery, forced labour, child labour and land in the timeline and on the page of their country, in the
words of their source, as sorts of their own.
Acceptance: each of the four sorts can be chosen.

**FR-074 The people** (Must)
InkCacao shall list the people in the order they lived and show for each a portrait where a sound one is held, dates, words and what
they are joined to. A credit that is disputed is shown on the page of each person it names.
Acceptance: the cocoa press names the patent's holder beside the usual story.

**FR-075 The patents** (Must)
InkCacao shall show a patent's drawing where it may be shown, with its number, the day it was filed and the day it was granted.
Acceptance: 8 patents show a drawing.

### 3.11 Phase 1: Laboratory

**FR-080 Every experiment** (Must)
InkCacao shall list the experiments and show on each its settings with their units, its result, a chart or a drawing, its formula, what it
takes for granted, its source and Start again; what it shows is labelled Worked out.
Acceptance: Start again gives the settings of the first start; 1.0.0 shows six.

**FR-081 Limits of a setting** (Must; the failure path of FR-080)
If a step would take a setting past its limit, then InkCacao shall leave it at the limit and write the limit beside it.
Masses run from 0 to 10,000 g, a ratio from 1 to 4 parts of chocolate to one of cream, a portion from 1 to 500 g, a temperature
from -273.15 to 300 °C.
Acceptance: the mass a recipe makes never reaches 0.

**FR-082 Recipe scaler** (Must)
When the reader sets the mass a recipe makes and the mass wanted, InkCacao shall show every ingredient's new mass; it shall say that
time and temperature do not grow with it.
Where a recipe is printed in cups and spoons, InkCacao shall offer it ½, 1½, 2 or 3 times over in the printed units and turn none of them
into a mass.
Acceptance: 200 g of chocolate and 100 g of cream for 300 g become 500 g and 250 g for 750 g. "2 cups" made 1½ times over reads "3 cups".

**FR-083 Make-up of a mix** (Must)
When the reader sets the masses of up to six ingredients, InkCacao shall show the share of fat, sugars and the rest from the food
table it names; an ingredient with no figure adds to "not known", never to 0.
Acceptance: the shares and "not known" add up to 100%.

**FR-084 Cocoa percentage** (Must)
When the reader sets cocoa mass, added cocoa butter, cocoa powder, sugar and milk powder, InkCacao shall show the share that comes from
the bean; it shall say that a label follows the law of its country.
Acceptance: 600 g of mass, 100 g of butter and 300 g of sugar give 70%.

**FR-085 Ganache** (Must)
When the reader sets a ratio of chocolate to cream and a total, InkCacao shall show both masses; it shall say nothing of how long it keeps.
Acceptance: 2 to 1 and 450 g give 300 g and 150 g.

**FR-086 Amount of theobromine and caffeine** (Must)
When the reader chooses a product of a food table and a mass, InkCacao shall show the amount of both with the number of samples behind
it and the least and the most where the table gives them.
Acceptance: worked twice apart from the app before it is built.

**FR-087 Temperature** (Must)
When the reader sets a temperature, InkCacao shall show it in °C, K and °F.
Acceptance: 45 °C is 318.15 K and 113 °F; nothing goes below 0 K.

**FR-088 Not advice** (Must)
InkCacao shall write on the experiment with theobromine and caffeine that it works out what is in a portion and says nothing of how much
to eat.
Acceptance: inspection of the golden images.

### 3.12 Phase 2: My chocolate

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to FR-005, FR-011 to FR-021 hold for each.

**FR-090 A tasting** (Must, phase 2)
When the reader writes down a tasting, InkCacao shall keep it by hand first, by keys where wanted: name, maker, kind, origin,
percentage, lot, date; look, snap, melt, aroma, taste, finish; stars if wanted. The words offered for taste are the app's own.
Acceptance: an entry is there after a restart; an update of the app leaves it as it was.

**FR-091 Blind tasting** (Must, phase 2)
When the reader starts a blind tasting, InkCacao shall give each piece a number by chance and keep the names covered until asked.
Acceptance: the names show only after the last piece or when asked.

**FR-092 My recipes and batches** (Must, phase 2)
When the reader takes a copy of a recipe or starts one of their own, InkCacao shall keep it apart from those built in; a batch keeps
the recipe as it was, the temperatures reached and how it came out.
Acceptance: changing the recipe later leaves the batch as it was.

**FR-093 What a batch cost** (Must, phase 2)
When the reader enters what an ingredient cost, InkCacao shall show the cost of the batch and of one piece; an unknown cost is named, never
left out silently.
Acceptance: 0.5 kg at 12.00 a kg adds 6.00.

**FR-094 Side by side** (Must, phase 2)
When the reader chooses two or three entries, InkCacao shall show them side by side; what one of them lacks reads "not written down".
Acceptance: a test with an entry that has only a name.

**FR-095 A copy out and in** (Must, phase 2)
When the reader asks for a copy, InkCacao shall write all entries as JSON and as CSV into one folder on the tablet and name it; when the
reader brings a copy in, InkCacao shall say what is new and what is already there before it adds anything.
Acceptance: a copy brought in twice adds nothing the second time.

**FR-096 A copy that cannot be read** (Must, phase 2; the failure path of FR-095)
If a copy is not whole or not InkCacao's, then InkCacao shall say so, name the place of the fault and change nothing.
Acceptance: a file cut short leaves the entries as they were.

**FR-097 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, InkCacao shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-098 An entry that cannot be saved** (Must, phase 2; the failure path of FR-090 to FR-093)
If an entry cannot be saved, then InkCacao shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

### 3.13 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a drawing no part lies over another by more than the width of a drawn line, unless the data names the pair | A test that steps each through its stages |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, lines in their dashes, parts carry numbers | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every chocolate, drink or variety; that a study's figures are those of chocolate in general. Both are said in About these figures.

### 3.14 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.15 Data requirements

- **Countries:** harvest, area and yield by year, each with its flag; growing places with their position where one is known.
- **Things** (parts, steps, tools, machines, chocolates, drinks, techniques, faults), **principles, customs, people, moments:** a
  stable name, other names, words with their source and what each leads to.
- **Recipes:** amounts as the source prints them with their units, words, cautions.
- **Measurements:** the value as printed, its unit, basis and conditions, its spread, its number of samples, whether it is held back and
  why.
- **Laws:** the words, the figures and the law each comes from.
- **Drawings in stages:** the outline of every part and its place at every stage.
- **Photographs:** each with its maker, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the settings of the experiments, the pens as last left and articles; from 1.1.0 the reader's own
  entries. They stay until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, recipes and articles, each from a recorded revision |
| Open papers | CC BY, paper by paper | Measurements, series and sentences |
| Motamayor and others, 2008 | Public domain by its own declaration | The ten clusters |
| Kew, World Checklist of Vascular Plants | CC BY 3.0 | Names and where species are native |
| FAOSTAT | CC BY 4.0 with terms of FAO's own (Q-1) | Harvest, area and yield; trade is not built into 1.0.0 |
| National food tables of the United States, France, Germany, Denmark, Australia, the United Kingdom, Switzerland and Canada | CC0, CC BY 4.0, open government licences, terms of its own for Switzerland | Composition, theobromine, caffeine |
| Laws of England, the European Union and the United States | Open Government Licence v3.0 for the first two, as legislation.gov.uk gives them; a work of the United States government | Definitions |
| National Health Service, Food Standards Agency, Food and Drug Administration | Open Government Licence v3.0; a work of the United States government | Words on burns, chilling and raw egg |
| Old cookery books, Knapp 1920, Head 1903, patents of the United States | Out of copyright in the United States | Recipes, dates, drawings |
| Two patents of the United Kingdom | Facts alone are taken | Numbers, titles and dates |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

Left out: the Codex, whose terms allow non-commercial use only; the drawings in Knapp's book of 1920, since the year of the author's death was not found.
The law shown is that of the day it was read; the app says which day.

InkCacao is not connected with any of them, nor with any maker of chocolate or machines; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Names in other languages keep their accents; those in
letters the type does not hold are written in Latin letters.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a study's figure taken for the reader's own bar; FR-061 to FR-063 and FR-088 answer it. The next is food that
spoils: FR-068. The next is hot syrup: FR-070. The next is an allergen: the app never says that anything is free of one.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Parchment, cocoa brown and burgundy | Pure colours on white | Muted shades read as grey on this panel |
| Ten sections with Discover and Reference | Eleven tiles on a front page with the chocolate of the day; Find, Bookmarks and About these figures from every page | As the other apps |
| The journal in the same first run of phases | A release of its own, straight after | The encyclopaedia need not wait for it |
| Original summaries | Sentences of the sources, unchanged | No text written by AI |
| A tempering curve to explore | A drawing marked Schematic with the temperatures of a named source | No free measured curve was found |
| Theobromine by type of product | One chart for each study, with its number of samples | The figures by product rest on one table with 2 to 9 samples |
| Sound of the snap | Measured strength of the bar | No free measurement of the sound was found |
| Certificates, direct trade and farmers' incomes | What dated moments and open sources say, in their words | No verdicts on labels |
| Prices of cacao | Not offered | The question of InkBrew's Q-2 is open |
| A wheel of flavours | Words of the app's own, in phase 2 | Others' wheels are not free |
| Handwriting where available | Handwriting first | The pen is why people own this tablet |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-1 | FAO's own terms bar the use of its figures "for or in conjunction with the promotion of a commercial enterprise". The user agreed to them for InkBrew; do they hold for InkCacao as well? | The user | Answered on 28 December 2026: yes, the harvest figures are shown. |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheFrontPage` |
| FR-002 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; the golden images of `cmd/screenshot`, each looked at beside its drawing; `application`: `TestEverySentenceHasItsSource` |
| FR-004 | `application`: `TestEveryPageIsThere`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-005 | `application`: `TestEveryPageIsThere`, `TestOneCountry`, `TestALandWithLittle`; `tests/fit`: `TestEveryPageFits` |
| FR-006 | `application/leaves`: `TestBookmarks` and the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-007 | `application/leaves`: `TestBookmarks`, in reMarkablePro-common |
| FR-008 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-009 | `application`: `TestASettingStays` |
| FR-010 | `ui/atlas/loop`: `TestTheMenu`, in reMarkablePro-common |
| FR-011 | `cmd/packcacao`: `TestAGoodListPasses`, `TestEachPartFindsItsFault`; `application`: `TestEverySentenceHasItsSource` |
| FR-012 | `application`: `TestArticlesAndNotes`; the `ui/atlas/loop` and `infrastructure/wikipedia` tests, in reMarkablePro-common |
| FR-013 | `ui/atlas/loop`: `TestArticlesThatDoNotCome`, in reMarkablePro-common |
| FR-014 | `application`: `TestFindsByOtherNames` |
| FR-015 | `tests/fit`: `TestEveryPageFits`; `ui/atlas/loop`: `TestFinding`, in reMarkablePro-common |
| FR-016 | `application`: `TestArticlesAndNotes`; `ui/atlas/loop`: `TestNotes`, in reMarkablePro-common |
| FR-017 | `ui/writing`: `TestInkThatCannotBeSaved`, in reMarkablePro-common |
| FR-018 | `cmd/packcacao`: `TestTheFontsHaveEveryLetter`; `application`: `TestEveryPageIsThere`, `TestFindsByOtherNames`; `tests/fit`: `TestEveryPageFits` |
| FR-019 | `application`: `TestTheFrontPage` |
| FR-020 | `application`: `TestEveryPageIsThere`, `TestALandWithLittle` |
| FR-021 | `application`: `TestEveryPageIsThere`, `TestNoSuchPage` |
| FR-022 | `application`: `TestTheMapOfHarvests`; `domain/lands`: `TestTheStepOfAHarvest` |
| FR-023 | `application`: `TestTheMapOfHarvests` |
| FR-024 | `application`: `TestTheCountriesAsAList`; `domain/lands`: `TestTheCountriesOfAYear` |
| FR-025 | `application`: `TestOneCountry`, `TestACountryIsNotTakenForItsPlaces` |
| FR-026 | `application`: `TestOneCountry`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-027 | `application`: `TestTheMapOfHarvests` |
| FR-030 | `application`: `TestThePlant` |
| FR-031 | `application`: `TestThePodCutThrough` |
| FR-032 | `application`: `TestClustersAndOldNames` |
| FR-033 | `application`: `TestClustersAndOldNames` |
| FR-034 | `application`: `TestThePlant` |
| FR-035 | `application`: `TestTheSteps` |
| FR-036 | `application`: `TestTheSteps` |
| FR-037 | `application`: `TestDaysInTheHeap` |
| FR-038 | `application`: `TestDaysInTheHeap`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-039 | `application`: `TestTheMachines`; `domain/machines`: `TestEveryStageIsWhole` |
| FR-040 | `application`: `TestTheMachines`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-042 | `application`: `TestTheKinds` |
| FR-043 | `application`: `TestOneKind` |
| FR-044 | `application`: `TestWhatTheLawCallsChocolate` |
| FR-045 | `application`: `TestWhatIsInIt` |
| FR-046 | `application`: `TestTheDrinks` |
| FR-050 | `application`: `TestSixForms` |
| FR-051 | `application`: `TestSixForms` |
| FR-052 | `application`: `TestTempering` |
| FR-053 | `application`: `TestBloomAndFat` |
| FR-054 | `application`: `TestBloomAndFat` |
| FR-056 | `application`: `TestThePrinciples` |
| FR-057 | `application`: `TestOnePrinciple` |
| FR-058 | `application`: `TestHowChocolateFlows`; `domain/flow`: `TestEachEquationHasItsOwnYield` |
| FR-059 | `application`: `TestWhatItSmellsOf`; `domain/measured`: `TestACompoundInABean` |
| FR-060 | `application`: `TestTwoMolecules` |
| FR-061 | `application`: `TestFiguresByFood` |
| FR-062 | `application`: `TestFiguresByFood` |
| FR-063 | `application`: `TestFiguresByFood`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-065 | `application`: `TestTheWorkshop` |
| FR-066 | `application`: `TestTheRecipes` |
| FR-067 | `application`: `TestOneRecipe` |
| FR-068 | `application`: `TestTheWarnings` |
| FR-069 | `application`: `TestWhenItGoesWrong` |
| FR-070 | `application`: `TestTheWarnings` |
| FR-071 | `application`: `TestThroughTime` |
| FR-072 | `application`: `TestThroughTime` |
| FR-073 | `application`: `TestLabourCanBeChosen`, `TestLabourInItsCountry` |
| FR-074 | `application`: `TestPeoplePatentsAndCustoms` |
| FR-075 | `application`: `TestPeoplePatentsAndCustoms` |
| FR-080 | `application`: `TestTheExperiments` |
| FR-081 | `application`: `TestEveryPageIsThere`, `TestTheExperiments` |
| FR-082 | `application`: `TestTheWorkedExamples` |
| FR-083 | `application`: `TestTheSharesMakeAWhole` |
| FR-084 | `application`: `TestTheWorkedExamples`; `domain/mixed`: `TestCocoaPercentage` |
| FR-085 | `application`: `TestTheWorkedExamples`; `domain/mixed`: `TestGanache` |
| FR-086 | `application`: `TestTheWorkedExamples`; `domain/measured`: `TestWithinAPiece` |
| FR-087 | `application`: `TestTheWorkedExamples` |
| FR-088 | `application`: `TestTheWorkedExamples`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-090 | `application`: `TestATastingIsWrittenDown`, `TestTastingsAreSorted`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-091 | `application`: `TestABlindTasting`, `TestTheNamesShowWhenAskedFor`, `TestHowManyAreTastedBlind`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-092 | `application`: `TestEveryRecipeIsCopied`, `TestMyRecipesAndBatches`; common `application/diary`: `TestABatchOfARecipe`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-093 | `application`: `TestMyRecipesAndBatches`; common `application/diary`: `TestCosts`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-094 | `application`: `TestSideBySide`; common `application/diary`: `TestSideBySide`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-095 | `application`: `TestWhatTheDiaryTells`; common `application/diary`: `TestACopy`, `TestBringingACopyIn`; common `infrastructure/records`: `TestCopies` |
| FR-096 | `application`: `TestWhatTheDiaryTells`; common `infrastructure/records`: `TestCopiesThatAreBroken` |
| FR-097 | `application`: `TestTheNotesGoWithTheEntry`; common `application/diary`: `TestDeleting` |
| FR-098 | `application`: `TestWhatTheDiaryTells`; common `application/diary`: `TestASaveThatFails` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packcacao` against the sources themselves |
| NFR-ACCURATE-002 | `application`: `TestTheReferenceCases`; `domain/measured`: `TestWithinAPiece`; `domain/mixed`: `TestCocoaPercentage` |
| NFR-DIGITS-001 | the `application/leaves` tests, in reMarkablePro-common (`TestNumbers`) |
| NFR-GEOMETRY-001 | `domain/machines`: `TestNoPartLiesOverAnother` |
| NFR-COLOUR-001 | `application`: `TestEveryPageIsThere` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| NFR-LEGIBLE-001 | `tests/fit`: `TestEveryPageFits` |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtime` tests, in reMarkablePro-common |
