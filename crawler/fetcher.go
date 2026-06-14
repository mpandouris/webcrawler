package crawler

import (
	"fmt"
	"io"
	"mime"
	"net/http"
)

// Fetch GETs url using the provided client and returns the response body for
// reading IF it is fetchable HTML: a 2xx status and a text/html content type.
//
// The client is injected rather than created here so that a single client (and
// its connection pool) is reused across the whole crawl, and so tests can pass
// an httptest client. Timeouts belong on the client, not on Fetch.
func Fetch(client *http.Client, url string) (io.ReadCloser, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch %s: unexpected status %d", url, resp.StatusCode)
	}

	// We only want to hand HTML to the parser. Parsing the media type (rather
	// than string-matching) means "text/html; charset=utf-8" is treated the
	// same as a bare "text/html". The header is available without reading the
	// body, so non-HTML responses are rejected before downloading their content.
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/html" {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch %s: not html (content-type %q)", url, resp.Header.Get("Content-Type"))
	}

	return resp.Body, nil
}
