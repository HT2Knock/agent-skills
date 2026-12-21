# Firecrawl Local reference

## Examples

Scrape one page and check it has content:

```bash
out="$TMPDIR/firecrawl/page.md"
firecrawl-local scrape https://example.com/docs --public-only --markdown > "$out"
wc -c "$out"          # expect more than a few hundred bytes
head -20 "$out"       # expect a heading, not "Please enable JS"
```

Map first, then crawl the part you need:

```bash
firecrawl-local map https://docs.example.com --search guides --limit 200 > "$TMPDIR/urls.json"
python3 -c 'import json,sys; print(len(json.load(open(sys.argv[1]))["links"]))' "$TMPDIR/urls.json"

firecrawl-local crawl https://docs.example.com/guides \
  --public-only --limit 30 --max-depth 2 \
  --out "$TMPDIR/firecrawl/example-guides"
```

`map` returns `{"success": true, "links": []}` for a host it cannot read, so
check the count before the crawl. Zero there means no sitemap and no readable
start page, not an empty site.

`crawl` writes one page per file, named `0001-<host>_<path>.md`, prints one line
per saved page to stdout, and prints a summary line to stderr with page count,
rate, and errors. Zero errors and the expected page count is the check.

Fetch several known URLs in one call, which is cheaper than a loop. Drop
`--markdown` for more than one URL: without it the output is a JSON array with
one envelope per page, so you can tell the pages apart. With `--markdown` the
pages run together with no separator.

```bash
firecrawl-local scrape https://a.example.com https://b.example.com --public-only \
  | python3 -c 'import json,sys; [print(d["data"]["metadata"]["sourceURL"], len(d["data"]["markdown"])) for d in json.load(sys.stdin)]'
```

## Failures

| Symptom                                                  | Cause                                          | Action                                                                                        |
| -------------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `dns error` on a path that starts with `/`               | `scrape` got a file path                       | serve the file on loopback                                                                    |
| `BLOCKED_TARGET ... private address`                     | `--public-only` with a loopback URL            | drop the flag for your own file                                                               |
| `unexpected argument '--public-only'`                    | `map` has no such flag                         | use `scrape` or `crawl` on the URLs that `map` returns                                        |
| Body says "Please enable JS", result has `blocked: true` | Bot wall. The local fetch got a challenge page | run `firecrawl-local login` once, so the cloud fallback can try. Some sites the cloud refuses |
| Empty output, no error                                   | Page needs a browser                           | add `--browser always`, then check with `wc -c`                                               |

## Limits

- Formats are `markdown`, `html`, `rawHtml`, and `links`. The `json` and
  `summary` formats, browser `actions`, and `interact` exist only on the cloud
  API.
- `map` reads sitemaps and the start page. It does not render JavaScript.
- `crawl` reads `robots.txt` unless you pass `--ignore-robots`.
- `--browser never` skips Chrome. Use it for a static page on a slow machine.
- The MCP lane (`firecrawl-local mcp`) is not used here. It starts the
  Node-based `firecrawl-mcp` server with 31 tools, most of them cloud-only. The
  commands in the skill cover the local jobs.

## Configuration

| Variable                  | Effect                                                   |
| ------------------------- | -------------------------------------------------------- |
| `FIRECRAWL_CLOUD`         | `auto` (default), `search`, or `off`                     |
| `FIRECRAWL_LOCAL_BROWSER` | `auto` (default), `never`, or `always`                   |
| `FIRECRAWL_CHROME_PATH`   | Chrome or Chromium to use instead of the system one      |
| `FIRECRAWL_API_KEY`       | Key for the cloud calls, used instead of the saved login |
