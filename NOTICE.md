# What each licence covers

InkCacao's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkCacao.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `moments.json` and `people.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Open papers:** under CC BY [4.0](https://creativecommons.org/licenses/by/4.0/) or
  [3.0](https://creativecommons.org/licenses/by/3.0/), paper by paper.
- **Motamayor and others, 2008:** in the public domain by its own declaration.
- **Old books:** out of copyright in the United States. [SOURCES.md](SOURCES.md) names each.
- **Patents of the United States and two of the United Kingdom:** numbers, titles, dates and names only; drawings of
  American ones old enough to be free.

The app names the source beside what it gave.

## Recipes

`recipes.json` holds recipes of Wikibooks (CC BY-SA 4.0), of open papers (CC BY 4.0) and of books out of copyright in the United
States. Each names its source. The amounts and the steps are as printed.

## Warnings

`warnings.json` holds words of the NHS website on burns and scalds and of the Food Standards Agency on chilling. Both are licensed under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). The words on raw egg are
those of the U.S. Food and Drug Administration, a work of the government of the United States.

## Laws

`laws.json` holds words of the Cocoa and Chocolate Products (England) Regulations 2003 and of Directive 2000/36/EC as legislation.gov.uk
gives them, under the Open Government Licence v3.0. Contains public sector information licensed under the Open Government Licence v3.0. The words of
21 CFR 163 are a work of the government of the United States. The law shown is that of the day it was read.

## Species

`species.json` holds names and areas from the World Checklist of Vascular Plants, version 16, of the Royal Botanic Gardens, Kew,
under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/). The areas are written in full here.

## Harvests

`lands.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of cocoa beans alone are kept, each with its flag. No figure is changed. FAO does not
  endorse InkCacao, its views or its use of the figures.

## Measured figures

`measured.json` and `tables.json` hold figures of open papers as they were printed, under CC BY.
[SOURCES.md](SOURCES.md) names each with its address.

## Food tables

`foods.json` and `figures.json` hold rows of eight tables. No value is changed.

- [Ciqual 2025](https://doi.org/10.5281/zenodo.17550133), France; [BLS 4.0](https://blsdb.de/download), Germany;
  [Frida 6.1](https://doi.org/10.11583/DTU.32312844), Denmark; the
  [Australian Food Composition Database, Release 3](https://www.foodstandards.gov.au/science-data/monitoringnutrients/afcd): CC BY 4.0.
- McCance and Widdowson's The Composition of Foods Integrated Dataset 2021 (CoFID): Open Government Licence v3.0.
- [Canadian Nutrient File](https://open.canada.ca/en/open-government-licence-canada): contains information licensed under the Open
  Government Licence of Canada.
- [Swiss Food Composition Database 7.1](https://naehrwertdaten.ch/en/downloads/): free to use with its source named.
- U.S. Department of Agriculture, Agricultural Research Service, FoodData Central, SR Legacy:
  [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Molecules

The atoms of `molecules.json` stand where PubChem has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons and the drawings of eight patents, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

InkCacao is not connected with any of these bodies, nor with any maker of chocolate or machines; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
