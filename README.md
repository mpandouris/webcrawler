# Web Crawler

A concurrent web crawler. Given a start URL it visits every page on the same
subdomain, printing each visited URL and the links found on it. External links
(other domains or subdomains) are listed but not followed.

## Exercise Description
We'd like you to write a simple web crawler in a programming language you're familiar with. Given a starting URL, the crawler should visit each URL it finds on the same domain. It should print each URL visited, and a list of links found on that page. The crawler should be limited to one subdomain - so when you start with https://crawlme.monzo.com/, it would crawl all pages on the crawlme.monzo.com website, but not follow external links, for example to facebook.com, monzo.com or community.monzo.com.

We would like to see your own implementation of a web crawler. Please do not use frameworks like scrapy or go-colly which handle all the crawling behind the scenes or someone else's code. You are welcome to use libraries to handle things like HTML parsing.

Ideally, write it as you would a production piece of code. This exercise is not meant to show us whether you can write code – we are more interested in how you design software. This means that we care less about a fancy UI or sitemap format, and more about how your program is structured: the trade-offs you've made, what behaviour the program exhibits, and your use of concurrency, test coverage, and so on.

## How to Use

```sh
# help - see all available Makefile targets
make help

# build the binary with default args
make build 

# run the binary with default args
#   ROOT_URL=https://crawlme.monzo.com/
#   WORKERS=5
#   TIMEOUT=10s
#   VERBOSITY=-4
make run WORKERS=1 

# custom build and run example with 2 Makefile variables
make run \
  ROOT_URL=http://google.com \
  WORKERS=1 

# run tests
make test          # run all tests with the -race flag

# test coverage
make cover-html
```

Flags:

| flag         | default                       | meaning                              |
|--------------|-------------------------------|--------------------------------------|
| `-rootURL`   | `https://crawlme.monzo.com/`  | URL to start crawling from           |
| `-workers`   | `5`                           | maximum number of concurrent fetches |
| `-timeout`   | `10s`                         | per-request HTTP timeout             |
| `-verbosity` | `-4` (debug)                  | slog level                           |

Output goes to stdout: each visited page on its own line, followed by its links
indented beneath it. Logs and the final summary go to stderr, so stdout stays a
clean report.

## Design

The program is one small package of single-responsibility pieces, each tested in
isolation, wired together by an orchestrator:

| file         | responsibility                                                            |
|--------------|---------------------------------------------------------------------------|
| `url.go`     | pure URL helpers: `Normalise` (resolve + canonicalise) and `SameHost`     |
| `parse.go`   | `Links` — extract `<a href>` values from HTML (`golang.org/x/net/html`)    |
| `fetcher.go` | `Fetch` — HTTP GET guarded by status and content-type checks              |
| `urlset.go`  | `URLSet` — a concurrency-safe set used to deduplicate visited URLs        |
| `crawler.go` | `Crawler` — fans work out across goroutines and assembles the above       |
| `main.go`    | flag parsing, wiring, and printing                                        |

### Concurrency model

Each URL is crawled in its own goroutine. Two primitives coordinate them:

- A **semaphore** (a buffered channel of `-workers` tokens) bounds the number of
  *concurrent fetches*, so we don't open thousands of sockets at once. The token
  is held only for the network work (fetch + parse), then released before
  results are emitted or links are followed.
- A **`sync.WaitGroup`** tracks outstanding work. A worker registers its children
  (`wg.Add`) *before* it marks itself done (`wg.Done`), so the counter never dips
  to zero while new work is still being discovered. A single goroutine does
  `wg.Wait()` then closes the results channel — the one safe moment to do so.

`Crawl` returns a channel of `Page` results. A **single consumer** (the print
loop in `main`) drains it, so each page's report is emitted atomically and never
interleaves with another goroutine's output — no print mutex needed.

### Termination

The crawler stops on its own on any finite site. The `URLSet` ensures each page
is claimed and crawled exactly once; a site is a finite graph, so eventually
every discovered link is already in the set, no new work is queued, the
WaitGroup reaches zero, and the results channel closes. No depth limit is needed
for correctness.

### URL handling decisions

`Normalise` produces the canonical key used for both deduplication and fetching:

- relative links are resolved against the page they were found on (RFC 3986, via  `net/url`), not the root
- the fragment (`#section`) is dropped (same resource)
- the **query string is kept** — `?page=2` is a genuinely different page, so stripping it would skip content
- the host is lower-cased and an empty path is canonicalised to `/`, so `http://host`, `http://HOST` and `http://host/` dedupe to one key
- `http` on the start host is coerced to `https` to match the start scheme
- non-`http(s)` links (`mailto:`, `tel:`, …) are rejected

Scope is an **exact host match** (`SameHost`): `crawlme.monzo.com` matches only
itself, which correctly excludes `community.monzo.com`, `monzo.com` and external
sites. The page's full link list is printed regardless, but only same-host links
are followed.

## Trade-offs and limitations

- **One goroutine per URL.** Goroutines are cheap, but on a very large site this
  is a lot of them (most parked on the semaphore). It is simple and deadlock-free
  (no shared bounded queue to block on); a fixed worker pool reading a queue
  would use fewer goroutines at the cost of more coordination.
- **No crawler-trap defence.** A site that generates infinite *unique* URLs (e.g.
  a calendar with an endless "next month" link) would never terminate, because
  the visited set never sees a repeat. `crawlme.monzo.com` has no such trap; for
  an arbitrary site I would add a `-max-pages` ceiling as a safety valve.
- **`robots.txt` is not honoured** and there is no politeness delay or rate limit.
  For crawling sites we don't own, both would be required.
- **In-memory state.** The visited set lives in memory, bounding the crawl to
  what fits in RAM. A very large crawl would need an external/persistent store.
- **Links are reported as found** (raw `href` values, including duplicates and
  off-site links), not resolved to absolute URLs — faithful to "links found on
  the page" rather than a deduplicated sitemap.
