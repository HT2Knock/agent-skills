---
name: firecrawl-local
description: >-
  Convert a web page, JavaScript-rendered SPA, PDF, DOCX, or XLSX to clean
  markdown, and crawl or map a docs site on this machine. Use when webfetch
  returns navigation noise or blocked content, when a page needs only its main
  content, when one docs site needs many pages at once, or when a local PDF or
  Office file must become markdown.
---

# Firecrawl Local

`firecrawl-local` scrapes one page, crawls a site, lists a site's URLs, and
turns a document into markdown. Chrome renders pages that need JavaScript. The
main content is kept and the navigation is dropped.

## Pick the job

| Job                        | Command                                                                                 |
| -------------------------- | --------------------------------------------------------------------------------------- |
| One page as clean markdown | `firecrawl-local scrape <url> --public-only --markdown`                                 |
| Many pages of one site     | `firecrawl-local crawl <url> --public-only --limit 50 --out "$TMPDIR/firecrawl/<site>"` |
| The URL list of a site     | `firecrawl-local map <url> --search <text>`                                             |
| A local PDF, DOCX, or XLSX | serve the file on loopback, then `scrape` that URL (see below)                          |
| A screenshot or a click    | not this tool. Use the browse skill                                                    |

Reach for this tool first on documentation pages. On one Tailwind docs page it
returned 2,736 characters where `webfetch` returned the full navigation sidebar
and a repeated footer. Keep `webfetch` for JSON, plain text, and one small page
where the noise does not matter.

## Rules

- Pass `--public-only` when the URL comes from a page, a search result, or the
  model. The flag refuses `localhost` and private ranges, which closes the route
  a page with hidden instructions would use to reach your own network.
- Write crawl output to `$TMPDIR/firecrawl/<site>`. Crawl output is scratch
  data. It does not belong in a repo.
- Read the result before you rely on it. A blocked page returns a challenge body
  with a `200` status, not an error.
- `--browser auto` starts Chrome when the static fetch looks empty. Pass
  `--browser always` when you know the page writes its text with a script, and
  `--browser never` to keep a static page fast.
- Use the browse skill for a page behind a login. Firecrawl uses a throwaway
  profile and holds no session of the user.
- Ask before a crawl above about 100 pages. Each page is a network request, and
  a wide crawl on a small site is unfriendly.
- Local work needs no key and spends no credits. `search` and the fallback for a
  blocked page go to Firecrawl Cloud and spend credits.

## Local files

`scrape` takes URLs only. A file path becomes a broken URL. Serve the file on
loopback, then scrape it. Drop `--public-only` for this call: the target is your
own machine, and the flag refuses it.

```bash
tmp="$TMPDIR/firecrawl/doc"
mkdir -p "$tmp" && cp ~/Downloads/report.pdf "$tmp/doc.pdf"
( cd "$tmp" && python3 -m http.server 8765 >/dev/null 2>&1 & echo $! > "$tmp/pid" )

firecrawl-local scrape http://127.0.0.1:8765/doc.pdf --markdown > "$tmp/doc.md"
kill "$(cat "$tmp/pid")"
```

A 1.3 MB PDF became 89 KB of markdown in about four seconds, with headings and
the table of contents intact.

## Setup

Sign in once per machine with `firecrawl-local login`. It saves the key where
the Firecrawl CLI keeps it, and the cloud fallback uses it.

Examples, the failure table, the limits, and the environment variables:
[reference.md](reference.md).
