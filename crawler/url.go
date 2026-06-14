package crawler

import (
	"net/url"
	"strings"
)

// Normalise resolves href against the page it was found on (base),
// and returns the canonical form used as the dedup/visited key.
// ok == false means "not a crawlable http(s) URL" (e.g. mailto:, tel:, javascript:, garbage).
func Normalise(base, href string) (normalised string, ok bool) {
	switch {
	case base == "":
		return "", false
	case href == "":
		return "", false
	}

	baseURL, err := url.Parse(base)
	if err != nil {
		return "", false
	}

	relPath, err := url.Parse(href)
	if err != nil {
		return "", false
	}

	u := baseURL.ResolveReference(relPath)
	u.Fragment = ""

	// hostnames are case-insensitive, so canonicalise for a stable dedup key
	// (Host, not Hostname(), to preserve any :port)
	u.Host = strings.ToLower(u.Host)

	// an empty path is the root, so "http://host" and "http://host/" must
	// dedupe to the same key
	if u.Path == "" {
		u.Path = "/"
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", false
	}

	// enforce base URL scheme to avoid visiting the same URL with a different scheme and repeat the same scrape
	u.Scheme = baseURL.Scheme

	return u.String(), true
}

// SameHost reports whether u is on the same subdomain as the start URL.
func SameHost(start, u string) bool {
	switch {
	case start == "":
		return false
	case u == "":
		return false
	}

	startURL, err := url.Parse(start)
	if err != nil {
		return false
	}

	uURL, err := url.Parse(u)
	if err != nil {
		return false
	}

	// hostnames are case-insensitive; compare only the host so path case is preserved
	return strings.EqualFold(startURL.Hostname(), uURL.Hostname())
}
