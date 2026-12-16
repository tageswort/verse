# Sources

`eng-web-c.vpl.txt.gz` contains the unmodified verse-per-line text from the World English Bible (Catholic) archive downloaded on 16 December 2026. It includes 73 books and 35,408 verse references, of which 29 have empty text in the source. PostgreSQL preserves those references with null text. The publisher's public-domain notice is bundled alongside the text. [Edition and downloads](https://ebible.org/find/show.php?id=eng-web-c)

The SHA-256 of the source ZIP is `1f2da2988d08868f689bec6424a9435dcac726ed2a88e987cac2c07c759dde20`.

`liturgy-2027.json.gz` is a civil-year projection of Liturgical Calendar API v5.7 responses downloaded on 16 December 2026. Each day contains the season, Sunday and weekday cycle, and the calendar events for that date. English Scripture citations come from the upstream corpus at commit `b231590995b44772bb8f34dc196902e12f1cca14`, with US overrides applied to the US profiles. API-provided citations fill some entries. Readings preserve their service groupings and citation alternatives, which upstream separates with a pipe character. The upstream Apache 2.0 license accompanies this derived snapshot. [API documentation](https://litcal.johnromanodorazio.com/dist/) · [Citation corpus](https://github.com/Liturgical-Calendar/LiturgicalCalendarAPI/blob/b231590995b44772bb8f34dc196902e12f1cca14/jsondata/sourcedata/rite/roman/lectionary/README.md)

| Profile | Scope |
| --- | --- |
| `nz` | General Roman calendar with Epiphany, Ascension, and Corpus Christi on Sunday. The NZ bishops' calendar is the review reference for local observances and transfers. |
| `de` | General Roman calendar with Epiphany on 6 January and Ascension and Corpus Christi on Thursday. Schott is the review reference for the regional German-language calendar. |
| `us` | US national calendar with Sunday Ascension. USCCB's annual calendar is the review reference. |
| `us-ascension-thursday` | US national profile with the 6 and 9 May entries supplied by the Boston profile to match the Thursday Ascension schedule. |

Each profile has a dated event and at least one set of citations per day. Some individual events have missing citations. The NZ and German profiles still need local feast and reading review. The seed preserves calendar events and options for that review. Use the source date and original citations when checking differences in versification. [NZ National Calendar](https://catholic.org.nz/resources/national-calendar-2027) · [Schott calendar](https://schott.erzabtei-beuron.de/register/kalendarium/index.html) · [USCCB 2027 calendar](https://www.usccb.org/resources/2027cal.pdf)

## Redistribution

Include this source record, the [eBible.org notice](eng-web-c.notice.html), and the [upstream Apache 2.0 license](LiturgicalCalendarAPI.LICENSE) with releases containing the seed data, including binaries that embed it. Use the World English Bible name for faithful copies of the translation. [Publisher's public-domain and trademark notice](https://ebible.org/eng-web-c/copyright.htm) · [Apache 2.0 redistribution terms](https://www.apache.org/licenses/LICENSE-2.0#redistribution)

The bishops' calendars and Schott are references for verification. The seed bundles calendar metadata and Scripture citations from Liturgical Calendar API. Link readers to the publisher for official lectionary wording. Check the publisher's terms before importing a complete calendar table or republishing text from a local lectionary. [NZCBC terms](https://www.catholic.org.nz/resources/tems-of-use) · [Schott copyright credit](https://schott.erzabtei-beuron.de/impressum.html) · [USCCB permissions](https://www.usccb.org/es/node/48245)
