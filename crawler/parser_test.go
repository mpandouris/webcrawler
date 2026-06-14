package crawler

import (
	"slices"
	"strings"
	"testing"
)

func TestLinks(t *testing.T) {
	tcs := []struct {
		Description string
		HTML        string
		Expected    []string
	}{
		{
			Description: "single anchor",
			HTML:        `<a href="/about">About</a>`,
			Expected:    []string{"/about"},
		},
		{
			Description: "multiple anchors are returned in document order",
			HTML:        `<a href="/a">A</a><a href="/b">B</a><a href="/c">C</a>`,
			Expected:    []string{"/a", "/b", "/c"},
		},
		{
			Description: "absolute and relative hrefs are returned verbatim",
			HTML:        `<a href="https://crawlme.monzo.com/x">x</a><a href="../rel">rel</a>`,
			Expected:    []string{"https://crawlme.monzo.com/x", "../rel"},
		},
		{
			Description: "href found when it is not the first attribute",
			HTML:        `<a class="nav-link" id="x" href="/about">About</a>`,
			Expected:    []string{"/about"},
		},
		{
			Description: "anchor with no attributes at all is skipped",
			HTML:        `<a>bare</a><a href="/real">real</a>`,
			Expected:    []string{"/real"},
		},
		{
			Description: "anchor without an href attribute is skipped",
			HTML:        `<a name="top">anchor</a><a href="/real">real</a>`,
			Expected:    []string{"/real"},
		},
		{
			Description: "anchors nested deep in the document are found",
			HTML:        `<html><body><div><ul><li><a href="/deep">deep</a></li></ul></div></body></html>`,
			Expected:    []string{"/deep"},
		},
		{
			Description: "duplicate hrefs are NOT deduplicated (caller's job)",
			HTML:        `<a href="/dup">1</a><a href="/dup">2</a>`,
			Expected:    []string{"/dup", "/dup"},
		},
		{
			Description: "non-anchor elements with url-like attributes are ignored",
			HTML:        `<img src="/img.png"><link rel="stylesheet" href="/style.css"><script src="/app.js"></script><a href="/page">p</a>`,
			Expected:    []string{"/page"},
		},
		{
			Description: "empty input yields no links",
			HTML:        ``,
			Expected:    nil,
		},
		{
			Description: "malformed html (unclosed tags) is still parsed leniently",
			HTML:        `<div><a href="/x">x<div><a href="/y">y`,
			Expected:    []string{"/x", "/y"},
		},
	}

	for _, tc := range tcs {
		got := Links(strings.NewReader(tc.HTML))
		if !slices.Equal(got, tc.Expected) {
			t.Errorf("%s: Links(...) = %v, want %v", tc.Description, got, tc.Expected)
		}
	}
}
