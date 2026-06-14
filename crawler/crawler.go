package crawler

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"
)

type (
	// Page is the result of visiting a single URL: the page that was visited and
	// the raw links found on it (in document order, including off-site links).
	Page struct {
		URL   string
		Links []string
	}

	// Crawler walks every page reachable on the start URL's subdomain. It fans the
	// work out across goroutines, bounding the number of concurrent fetches with a
	// semaphore, and deduplicates with a URLSet so a finite site terminates.
	Crawler struct {
		client     *http.Client
		start      string        // normalised start URL; also the scope for SameHost
		seen       *URLSet       // every URL ever claimed, so each page is crawled once
		fetchSlots chan struct{} // buffered channel bounds concurrent fetches to ease load on the server avoiding a DoS attach
		wg         sync.WaitGroup
		results    chan Page
	}
)

// New builds a Crawler.
// The workers variable caps the number of in-flight fetches.
// It returns an error if startURL cannot be normalised into a crawlable http(s) URL
// or if the number of workers are less than 1.
func New(client *http.Client, startURL string, workers int) (*Crawler, error) {
	start, ok := Normalise(startURL, startURL)
	if !ok {
		return nil, fmt.Errorf("invalid start url: %q", startURL)
	}

	if workers < 1 {
		return nil, fmt.Errorf("number of workers cannot be less than 1")
	}

	return &Crawler{
		client:     client,
		start:      start,
		seen:       NewURLSet(),
		fetchSlots: make(chan struct{}, workers),
		results:    make(chan Page),
	}, nil
}

// Crawl starts the crawl and returns a channel of visited pages. The channel is
// closed once the whole site has been crawled, so the caller can simply range
// over it. Printing/collection is the caller's concern, which keeps the core
// crawl logic testable.
func (c *Crawler) Crawl() <-chan Page {
	c.enqueue(c.start)

	go func() {
		c.wg.Wait()
		close(c.results)
	}()

	return c.results
}

func (c *Crawler) enqueue(url string) {
	if !c.seen.Add(url) {
		return
	}
	c.wg.Add(1)
	go c.crawl(url)
}

// crawl fetches one page, emits it, and follows its in-scope links.
func (c *Crawler) crawl(pageURL string) {
	defer c.wg.Done()

	links, err := c.fetchAndParse(pageURL)
	if err != nil {
		slog.Warn("skipping page", "url", pageURL, "err", err)
		return
	}

	c.results <- Page{
		URL:   pageURL,
		Links: links,
	}

	// Follow only links that resolve to a crawlable URL on the same subdomain.
	for _, href := range links {
		target, ok := Normalise(pageURL, href)
		if !ok {
			continue
		}
		if !SameHost(c.start, target) {
			continue
		}
		c.enqueue(target)
	}
}

// fetchAndParse holds a fetch slot for the duration of the network work only,
// so that emitting results and following links never occupy a fetch slot.
func (c *Crawler) fetchAndParse(pageURL string) ([]string, error) {
	c.fetchSlots <- struct{}{}
	defer func() {
		<-c.fetchSlots // release the slot for further fetches
	}()

	body, err := Fetch(c.client, pageURL)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	return Links(body), nil
}
