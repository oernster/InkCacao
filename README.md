# InkCacao

From the cacao tree to the chocolate bar, for the eInk reMarkable Paper Pro device

![The front page in landscape: the chocolate of the day beside the twelve subjects](docs/inkcacao-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkcacao-front-portrait.png).*

It goes from a flower on the trunk to a bar that snaps: the harvest, the heap where the beans ferment, the machines of the factory,
the six ways cocoa butter sets, the drinks that are older than any bar and a history told plainly. Everything but the
full articles is built in, so that part needs no network.

> **Commercial licences available.** InkCacao is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
eats chocolate, drinks it, makes it or wonders where it comes from. A bar from the corner shop is as welcome as one from a
single farm.

![A tasting in landscape: its name typed, its maker written by hand, a rating of 5 and a wheel of taste words](docs/inkcacao-tasting-landscape.png)

*My chocolate, with entries made up for the picture.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants advice on health, on how much chocolate to eat or on theobromine and caffeine: the app gives none.
- Anyone who needs to know that a food is safe to keep or free of an allergen: the app never says so.
- Anyone who wants to choose what to buy: no maker of today has a page and no brand, farm or label is judged.
- Anyone who wants to be told how a batch will set or shine: its laboratory does arithmetic and foretells nothing.

## What it does

- **World:** the harvest of 62 countries, year by year from 1961 to 2024, on a map and in a list, with 66 places where cacao grows or grew.
- **Plant:** 41 species of *Theobroma*, the parts of the plant, ten genetic clusters, the older trade names, what harms the tree.
- **Pod to bar:** 13 steps, 15 heaps as they were measured day by day and 11 machines cut open, stage by stage.
- **Chocolate:** 15 kinds, one that the law does not call chocolate, 41 sweets made of it, what the law of England, the European Union and the United States calls chocolate, what 100 g holds.
- **Drinks:** 27 of them, 11 from before the bar.
- **Crystals:** the six ways cocoa butter sets, tempering, bloom and which fats are in it.
- **Science:** 15 principles in seven groups, how melted chocolate flows, what a bean smells of and 18 molecules.
- **Theobromine:** with caffeine, study by study and table by table, each figure with its basis.
- **Workshop:** 103 recipes, each with its source, 5 ways of tempering and covering, 10 tools and 6 things that go wrong.
- **History:** 119 dated moments, 29 people, 31 patents and 32 customs. Slavery, forced labour and child labour are told plainly.
- **Laboratory:** a recipe made more or less, the make-up of a mix, cocoa percentage, ganache, theobromine and caffeine in a piece,
  temperature.
- **My chocolate:** a diary of your own. Write down what you taste by hand or by keys, with taste words, a rating and where the cacao grew.
  Taste blind: the names stay covered until the last piece has a rating or you ask. Keep your own recipes and batches, what a batch cost and two or three side by side.
  One button writes a copy of it all on the tablet; it can be brought in again.
- **Chocolate of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source gives is
written "not known". A study's figures are those of its own beans or bars, not of yours. Foods of two tables never stand side by side. InkCacao
does not hold every chocolate, recipe or custom.

What you write in My chocolate is yours: InkCacao marks it so, does not check it and keeps it until you delete it. A copy of it
holds no page of Notes.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers; old books |
| Recipes | [Wikibooks](https://en.wikibooks.org); old cookery books; open papers |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Species | [World Checklist of Vascular Plants](https://powo.science.kew.org/) of the Royal Botanic Gardens, Kew |
| Heaps, machines, flow, aroma | open papers under CC BY |
| Food tables | of the United States, Canada, Britain, Germany, France, Denmark, Switzerland and Australia |
| Laws | [legislation.gov.uk](https://www.legislation.gov.uk); the Code of Federal Regulations of the United States |
| Burns, chilling, raw egg | the NHS website; the Food Standards Agency; the U.S. Food and Drug Administration |
| Molecules | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkCacao/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkCacao and press Install.
4. Open AppLoad on the tablet and start InkCacao.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkCacao.git
Set-Location InkCacao
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkCacao.git
cd InkCacao
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkCacao takes about 51 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkCacao is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkCacao" width="120"></a>

## Licence

© Oliver Ernster. InkCacao's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
