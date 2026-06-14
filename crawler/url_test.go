package crawler

import (
	"testing"
)

func TestNormalise(t *testing.T) {

	type Result struct {
		Normalised string
		Ok         bool
	}

	const baseURL = "https://crawlme.monzo.com/test/"

	tcs := []struct {
		Description string
		Base        string
		Href        string
		Expected    Result
	}{
		{
			Description: "success no leading /",
			Base:        baseURL,
			Href:        "about",
			Expected: Result{
				Normalised: baseURL + "about",
				Ok:         true,
			},
		},
		{
			Description: "success with leading /",
			Base:        baseURL,
			Href:        "/about",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/about",
				Ok:         true,
			},
		},
		{
			Description: "success - go a level up",
			Base:        baseURL,
			Href:        "../jobs",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/jobs",
				Ok:         true,
			},
		},
		{
			Description: "success - drop fragment",
			Base:        baseURL,
			Href:        "https://crawlme.monzo.com/x#bio",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/x",
				Ok:         true,
			},
		},
		{
			Description: "success - scheme enforcement",
			Base:        baseURL,
			Href:        "http://crawlme.monzo.com/x",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/x",
				Ok:         true,
			},
		},
		{
			Description: "success - protocol-relative href",
			Base:        baseURL,
			Href:        "//crawlme.monzo.com/x",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/x",
				Ok:         true,
			},
		},
		{
			Description: "success - unchanged URL",
			Base:        baseURL,
			Href:        "https://crawlme.monzo.com/blog?page=2",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/blog?page=2",
				Ok:         true,
			},
		},
		{
			Description: "success - empty path becomes root slash",
			Base:        baseURL,
			Href:        "https://crawlme.monzo.com",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/",
				Ok:         true,
			},
		},
		{
			Description: "success - host is lowercased for dedup",
			Base:        baseURL,
			Href:        "https://CRAWLME.monzo.com/x",
			Expected: Result{
				Normalised: "https://crawlme.monzo.com/x",
				Ok:         true,
			},
		},
		{
			Description: "rejected - non-http(s) scheme",
			Base:        baseURL,
			Href:        "mailto:hi@monzo.com",
			Expected: Result{
				Normalised: "",
				Ok:         false,
			},
		},
		{
			Description: "rejected - empty base",
			Base:        "",
			Href:        "/about",
			Expected: Result{
				Normalised: "",
				Ok:         false,
			},
		},
		{
			Description: "rejected - empty href",
			Base:        baseURL,
			Href:        "",
			Expected: Result{
				Normalised: "",
				Ok:         false,
			},
		},
		{
			Description: "rejected - unparseable base",
			Base:        "://%%%bad",
			Href:        "/about",
			Expected: Result{
				Normalised: "",
				Ok:         false,
			},
		},
		{
			Description: "rejected - unparseable href",
			Base:        baseURL,
			Href:        "://%%%bad",
			Expected: Result{
				Normalised: "",
				Ok:         false,
			},
		},
	}

	for _, tc := range tcs {
		n, ok := Normalise(tc.Base, tc.Href)
		if n != tc.Expected.Normalised || ok != tc.Expected.Ok {
			t.Errorf("%s: expected '%v' but got '%v'", tc.Description, tc.Expected, Result{Normalised: n, Ok: ok})
		}
	}
}

func TestSameHost(t *testing.T) {

	const start = "https://crawlme.monzo.com/"

	tcs := []struct {
		Description string
		Start       string
		URL         string
		Expected    bool
	}{
		{
			Description: "same host, exact match",
			Start:       start,
			URL:         "https://crawlme.monzo.com/about",
			Expected:    true,
		},
		{
			Description: "same host, different path is irrelevant",
			Start:       start,
			URL:         "https://crawlme.monzo.com/blog/post/1?page=2",
			Expected:    true,
		},
		{
			Description: "same host, scheme is irrelevant to host comparison",
			Start:       start,
			URL:         "http://crawlme.monzo.com/about",
			Expected:    true,
		},
		{
			Description: "same host, case-insensitive",
			Start:       start,
			URL:         "https://CRAWLME.MONZO.COM/about",
			Expected:    true,
		},
		{
			Description: "different subdomain is rejected",
			Start:       start,
			URL:         "https://community.monzo.com/about",
			Expected:    false,
		},
		{
			Description: "parent domain is rejected",
			Start:       start,
			URL:         "https://monzo.com/about",
			Expected:    false,
		},
		{
			Description: "unrelated external domain is rejected",
			Start:       start,
			URL:         "https://facebook.com/monzo",
			Expected:    false,
		},
		{
			Description: "lookalike suffix is rejected (not a real subdomain)",
			Start:       start,
			URL:         "https://notcrawlme.monzo.com/about",
			Expected:    false,
		},
		{
			Description: "unparseable url is rejected",
			Start:       start,
			URL:         "://%%%not-a-url",
			Expected:    false,
		},
		{
			Description: "empty start is rejected",
			Start:       "",
			URL:         "https://crawlme.monzo.com/about",
			Expected:    false,
		},
		{
			Description: "empty url is rejected",
			Start:       start,
			URL:         "",
			Expected:    false,
		},
		{
			Description: "unparseable start is rejected",
			Start:       "://%%%bad",
			URL:         "https://crawlme.monzo.com/about",
			Expected:    false,
		},
	}

	for _, tc := range tcs {
		got := SameHost(tc.Start, tc.URL)
		if got != tc.Expected {
			t.Errorf("%s: SameHost(%q, %q) = %v, want %v", tc.Description, tc.Start, tc.URL, got, tc.Expected)
		}
	}
}
