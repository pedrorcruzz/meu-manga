# Pepper&Carrot

David Revoy, CC BY 4.0. The site publishes its sources, no scraping needed:

- `0_sources/episodes.json` — `name`, `total_pages`, `translated_languages` (cached 6 h).
- `0_sources/<name>/hi-res/<lang>_Pepper-and-Carrot_by-David-Revoy_E01P01.jpg` — pages;
  `…_E01.jpg` (no page) is the episode cover, used as the first page;
  `P00` is only a title banner (skipped). `pt` is Brazilian Portuguese.
- A few animated pages exist only as `.gif` (E04P05, E12P06, E28P02): the first frame is
  converted.
- `0_sources/<name>/hi-res/titles.json` — translated titles. Titles up to episode 39 are
  embedded (`titles.json` in the package) to avoid one request per episode; newer ones
  fall back to the English name in the list.
