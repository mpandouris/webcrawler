package crawler

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

// TestCrawl_StaysInScopeAndTerminates spins up a small linked site and asserts
// the crawler visits every in-scope page exactly once, follows a cycle without
// looping forever, and never leaves the host.
func TestCrawl_StaysInScopeAndTerminates(t *testing.T) {
	mux := http.NewServeMux()

	// "/" links to /a, /b, an off-site page, and a non-crawlable mailto link.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`
			<a href="/a">a</a>
			<a href="/b">b</a>
			<a href="https://facebook.com/monzo">external</a>
			<a href="mailto:hi@monzo.com">email</a>
		`))
	})

	// /a links to /b and back to / (creates a cycle).
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<a href="/b">b</a><a href="/">home</a>`))
	})

	// /b links back to /a (cycle) and to a dead link.
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<a href="/a">a</a><a href="/missing">missing</a>`))
	})

	// /missing returns 404 and must be tolerated (no panic, crawl continues).
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, err := New(srv.Client(), srv.URL, 5)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	visited := map[string]bool{}
	for page := range c.Crawl() {
		if visited[page.URL] {
			t.Errorf("page visited more than once: %s", page.URL)
		}
		visited[page.URL] = true
	}

	want := []string{srv.URL + "/", srv.URL + "/a", srv.URL + "/b"}
	got := make([]string, 0, len(visited))
	for u := range visited {
		got = append(got, u)
	}
	sort.Strings(got)
	sort.Strings(want)

	if len(got) != len(want) {
		t.Fatalf("visited %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("visited %v, want %v", got, want)
		}
	}

	// The external link must never be visited.
	for u := range visited {
		if u == "https://facebook.com/monzo" {
			t.Errorf("crawler left the host and visited %s", u)
		}
	}
}

// TestNew covers the constructor's validation and the happy path.
func TestNew(t *testing.T) {
	client := &http.Client{}

	tcs := []struct {
		Description string
		StartURL    string
		Workers     int
		WantErr     bool
	}{
		{
			Description: "valid start url and workers",
			StartURL:    "https://crawlme.monzo.com/",
			Workers:     5,
			WantErr:     false,
		},
		{
			Description: "start url that cannot be normalised",
			StartURL:    "mailto:hi@monzo.com",
			Workers:     5,
			WantErr:     true,
		},
		{
			Description: "workers below one",
			StartURL:    "https://crawlme.monzo.com/",
			Workers:     0,
			WantErr:     true,
		},
	}

	for _, tc := range tcs {
		c, err := New(client, tc.StartURL, tc.Workers)
		switch {
		case tc.WantErr && err == nil:
			t.Errorf("%s: New(client, %q, %d) = nil error, want an error", tc.Description, tc.StartURL, tc.Workers)
		case !tc.WantErr && err != nil:
			t.Errorf("%s: New(client, %q, %d) returned unexpected error: %v", tc.Description, tc.StartURL, tc.Workers, err)
		case !tc.WantErr && c == nil:
			t.Errorf("%s: New(client, %q, %d) returned a nil crawler", tc.Description, tc.StartURL, tc.Workers)
		}
	}
}
