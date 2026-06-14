package crawler

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestURLSetAdd(t *testing.T) {
	// Cases are applied in order to the SAME set, so each row depends on the ones
	// before it (that is the point of a dedup set).
	s := NewURLSet()

	tcs := []struct {
		Description string
		URL         string
		WantAdded   bool
	}{
		{
			Description: "first call for a new url returns true",
			URL:         "https://crawlme.monzo.com/a",
			WantAdded:   true,
		},
		{
			Description: "second call for the same url returns false",
			URL:         "https://crawlme.monzo.com/a",
			WantAdded:   false,
		},
		{
			Description: "first call for a different url returns true",
			URL:         "https://crawlme.monzo.com/b",
			WantAdded:   true,
		},
	}

	for _, tc := range tcs {
		if got := s.Add(tc.URL); got != tc.WantAdded {
			t.Errorf("%s: Add(%q) = %v, want %v", tc.Description, tc.URL, got, tc.WantAdded)
		}
	}
}

// TestURLSetAdd_Concurrent is the important one: it proves the check-and-claim is atomic.
// We fire N goroutines at the SAME url and assert that exactly ONE of them gets true.
// If the check and the insert weren't under a single lock, more than one goroutine could
// observe "absent" and we'd see claimed > 1
func TestURLSetAdd_Concurrent(t *testing.T) {
	s := NewURLSet()

	const goroutines = 200
	var claimed int64

	start := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			<-start // latch -  wait until it's released
			if s.Add("https://crawlme.monzo.com/contended") {
				atomic.AddInt64(&claimed, 1)
			}
		}()
	}

	// release the latch
	close(start)
	wg.Wait()

	if claimed != 1 {
		t.Fatalf("exactly one goroutine should claim the url, got %d", claimed)
	}
}
