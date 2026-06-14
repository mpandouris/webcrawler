package crawler

import (
	"io"

	"golang.org/x/net/html"
)

// Links extracts the href value of every <a> element in the HTML read from r and
// returns them in document order. Values are returned verbatim and not deduplicated.
func Links(r io.Reader) []string {
	var links []string
	tokenizer := html.NewTokenizer(r)
	for {
		tt := tokenizer.Next()

		switch tt {
		case html.ErrorToken: // io.EOF ends the stream and returns the slice
			return links

		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := tokenizer.TagName()
			switch {
			case string(name) != "a":
				continue
			case !hasAttr:
				continue
			}

			// href can appear anywhere in the attribute list (e.g. after class/id),
			// so scan every attribute rather than only the first.
			for {
				key, val, moreAttr := tokenizer.TagAttr()
				if string(key) == "href" {
					links = append(links, string(val))
				}
				if !moreAttr {
					break
				}
			}
		}
	}
}
