# Sources

`eng-web-c.vpl.txt.gz` contains the unmodified verse-per-line text from the World English Bible (Catholic) archive downloaded on 16 December 2026. It includes 73 books and 35,408 verse references, of which 29 have empty text in the source. PostgreSQL preserves those references with null text. The publisher's public-domain notice is bundled alongside the text. [Edition and downloads](https://ebible.org/find/show.php?id=eng-web-c)

The SHA-256 of the source ZIP is `1f2da2988d08868f689bec6424a9435dcac726ed2a88e987cac2c07c759dde20`.

`liturgy-2026.json.gz` and `liturgy-2027.json.gz` are civil-year projections of Liturgical Calendar API v5.7 responses downloaded on 18 December 2026, built by `cmd/calendar-snapshot`. Each day contains the season, Sunday and weekday cycle, and the calendar events for that date. English Scripture citations come from the upstream corpus at commit `b231590995b44772bb8f34dc196902e12f1cca14`, with US overrides applied to the US profiles. API-provided citations fill some entries. Readings preserve their service groupings and citation alternatives, which upstream separates with a pipe character. The upstream Apache 2.0 license accompanies this derived snapshot. [API documentation](https://litcal.johnromanodorazio.com/dist/) · [Citation corpus](https://github.com/Liturgical-Calendar/LiturgicalCalendarAPI/blob/b231590995b44772bb8f34dc196902e12f1cca14/jsondata/sourcedata/rite/roman/lectionary/README.md)

| Profile | Scope |
| --- | --- |
| `nz` | General Roman calendar with Epiphany, Ascension, and Corpus Christi on Sunday. The NZ bishops' calendar is the review reference for local observances and transfers. |
| `de` | General Roman calendar with Epiphany on 6 January and Ascension and Corpus Christi on Thursday. Schott is the review reference for the regional German-language calendar. |
| `us` | US national calendar with Sunday Ascension. USCCB's annual calendar is the review reference. |
| `us-ascension-thursday` | US national profile with the 6 and 9 May entries supplied by the Boston profile to match the Thursday Ascension schedule. |
| `ca`, `it`, `nl` | National calendars of Canada, Italy, and the Netherlands. |
| `at`, `au`, `be`, `br`, `es`, `fr`, `gb-england-wales`, `id`, `ie`, `mx`, `ph`, `pt` | General Roman calendar with the national dates for Epiphany, Ascension, and Corpus Christi. |

`calendar_test.go` lists the rule of each country for those three solemnities and checks both years. The resulting dates were checked on 18 December 2026 against the Ordo of the Liturgy Office for [England and Wales](https://www.liturgyoffice.org.uk/Calendar/2027/Ordo-2027.pdf), for 2027 the [French Ordo](https://liturgie.catholique.fr/wp-content/uploads/sites/11/2026/02/34-ORDO-2026-2027-ANNEE-B.pdf), and [GCatholic's national calendars](https://gcatholic.org/calendar/). GCatholic lists the Ascension in Italy on Thursday. The Italian profile follows the upstream national calendar, which keeps it on Sunday.

Each profile has a dated event and at least one set of citations per day. Some individual events have missing citations. Every profile marked as a General Roman calendar still needs local feast and reading review, because national patrons and proper feasts are missing. Belgium and Ireland also contain dioceses or regions with their own usage. The Italian and Dutch profiles use the general English citations where their conference prints another reading. The seed preserves calendar events and options for that review. Use the source date and original citations when checking differences in versification. [NZ National Calendar](https://catholic.org.nz/resources/national-calendar-2027) · [Schott calendar](https://schott.erzabtei-beuron.de/register/kalendarium/index.html) · [USCCB 2027 calendar](https://www.usccb.org/resources/2027cal.pdf)

`event-names-2026.json.gz` and `event-names-2027.json.gz` hold the event names in Dutch, French, German, Indonesian, Italian, Portuguese, and Spanish. They come from the same API and corpus, except the Indonesian names, which `names.json` supplies in full and which need review against the calendar of the Indonesian bishops' conference. `cmd/calendar-snapshot/names.json` adds weekday names in German, Portuguese, and Spanish and corrects entries in those languages. It also supplies English names for Dutch local feasts. Local observances in the US, Canada, and the Netherlands stay in English where the corpus has no translation.

## Redistribution

Include this source record, the [eBible.org notice](eng-web-c.notice.html), and the [upstream Apache 2.0 license](LiturgicalCalendarAPI.LICENSE) with releases containing the seed data, including binaries that embed it. Use the World English Bible name for faithful copies of the translation. [Publisher's public-domain and trademark notice](https://ebible.org/eng-web-c/copyright.htm) · [Apache 2.0 redistribution terms](https://www.apache.org/licenses/LICENSE-2.0#redistribution)

The bishops' calendars and Schott are references for verification. The seed bundles calendar metadata and Scripture citations from Liturgical Calendar API. Link readers to the publisher for official lectionary wording. Check the publisher's terms before importing a complete calendar table or republishing text from a local lectionary. [NZCBC terms](https://www.catholic.org.nz/resources/tems-of-use) · [Schott copyright credit](https://schott.erzabtei-beuron.de/impressum.html) · [USCCB permissions](https://www.usccb.org/es/node/48245)
