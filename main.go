package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"webcrawler/crawler"
)

func main() {
	verbosity := flag.Int("verbosity", -4, "log verbosity level - the higher the number, the more severe the log event - default is -4 (DEBUG)")
	workers := flag.Int("workers", 5, "number of concurrent fetches - default is 5")
	rootURL := flag.String("rootURL", "https://crawlme.monzo.com/", "the root url of where to start scraping - default is set to crawlme.monzo.com")
	timeout := flag.Duration("timeout", 10*time.Second, "per-request HTTP timeout - default is 10s")

	flag.Parse()

	slog.SetLogLoggerLevel(slog.Level(*verbosity))
	slog.Info("initiating crawl...",
		"workers", *workers,
		"rootURL", *rootURL,
		"timeout", *timeout,
		"verbosity", *verbosity,
	)

	client := &http.Client{Timeout: *timeout}

	crawler, err := crawler.New(client, *rootURL, *workers)
	if err != nil {
		slog.Error("failed to create new crawler", "error", err)
		os.Exit(1)
	}

	pages := 0
	start := time.Now()
	for page := range crawler.Crawl() {
		pages++
		fmt.Println(page.URL)
		for _, link := range page.Links {
			fmt.Printf("\t%s\n", link)
		}
	}
	end := time.Now()
	slog.Info("crawl complete",
		"started", start.Format(time.RFC3339),
		"finished", end.Format(time.RFC3339),
		"duration (seconds)", end.Sub(start).Seconds(),
		"pages", pages)
}
