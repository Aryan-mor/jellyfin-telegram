# Auto-add filter

The filter decides which titles from TMDB trending are added to the library automatically. It is
edited in the app (Sources, Auto-add filter) and in the setup wizard (Filter step, skippable).

## Scope

- Genre, language and network rules apply to titles added automatically from TMDB trending.
- An excluded or not-included country is also left out when a film or series is indexed into the
  library. That uses the origin country and the production countries from TMDB, or from Seerr when an
  external Jellyfin runs with it.
- A title somebody requested is still searched and indexed, whatever its country. A declined request
  does not count.
- Without an external Jellyfin the country rule applies to new files only. Titles that were in the
  library before their country was excluded stay there. With Seerr they are removed. The files stay
  in the channel either way.
- When TMDB cannot be asked, the file is let in.
- Direct files and News channels are copied before the title is identified. The country check
  happens at index time, once a TMDB id is known. A file with no TMDB id is not checked.

## Rules

Each part (genres, countries, languages, networks) has an include list and an exclude list:

| Include | Exclude | Result |
| --- | --- | --- |
| set | empty | only those values pass |
| empty | set | everything except those values passes |
| set | set | the include list passes, the exclude list is rejected (a value cannot be in both) |
| empty | empty | the part has no say |

- Parts are joined with OR for trending. A title is added when any part that has a rule accepts
  it. Example: exclude one country but include one network, and a series from that country on that
  network is still added to the trending search.
- The country rule is applied on its own at index time. An excluded country is not indexed, even
  when another part would have accepted the title for trending.
- When no part has any value, only titles with one of the default genres pass.
- Adult titles are blocked unless `allow_adult` is on, whatever the other rules say.

## Routes

Both pairs are behind the page's code guard (`?code=...`) and use the same handler.

- `GET /panel/auto-filter` and `GET /setup/auto-filter`
- `POST /panel/auto-filter` and `POST /setup/auto-filter`

### GET response

```json
{
  "filter": { "allow_adult": false, "genres": { "include": [], "exclude": [] }, "countries": { "include": [], "exclude": [] }, "languages": { "include": [], "exclude": [] }, "networks": { "include": [], "exclude": [] } },
  "configured": false,
  "default_genres": ["Action", "Adventure"],
  "options": {
    "genres": [{ "id": "Drama", "name": "Drama" }],
    "genres_source": "tmdb",
    "countries": [{ "id": "US", "name": "United States" }],
    "languages": [{ "id": "en", "name": "English" }],
    "networks": [{ "id": "netflix", "name": "Netflix" }]
  }
}
```

- `configured` is false while no part has a value. `default_genres` then decide.
- `genres_source` is `tmdb` when the genre list came from TMDB, otherwise `default`.
- Countries are ISO 3166-1 codes, languages ISO 639-1 codes, networks ids such as `netflix`. Names
  are in English.

### POST

Body: a `filter` object as above. Response: `{ "ok": true, "filter": Filter, "configured": bool }`,
or `{ "error": string }` with a 4xx/5xx status. Unknown country, language or network values, and a
value in both lists of one part, are rejected.

## Config keys

Saved to the settings file (`.env`) as comma separated lists. A key in the file wins over the
environment, so a change in the app applies without a restart.

| Key | Meaning |
| --- | --- |
| `AUTO_FILTER_ALLOW_ADULT` | `true` allows adult titles |
| `AUTO_FILTER_GENRES` / `AUTO_FILTER_EXCLUDE_GENRES` | genre names (English, TMDB) |
| `AUTO_FILTER_COUNTRIES` / `AUTO_FILTER_EXCLUDE_COUNTRIES` | origin country codes |
| `AUTO_FILTER_LANGUAGES` / `AUTO_FILTER_EXCLUDE_LANGUAGES` | original language codes |
| `AUTO_FILTER_NETWORKS` / `AUTO_FILTER_EXCLUDE_NETWORKS` | `netflix`, `prime_video`, `disney_plus`, `apple_tv_plus`, `hbo_max`, `hulu`, `paramount_plus` |

The older `TRENDING_ALLOW_ADULT`, `TRENDING_GENRES` and `TRENDING_EXCLUDE_GENRES` are read when the
matching `AUTO_FILTER_*` key is missing.
