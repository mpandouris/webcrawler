package crawler

import "sync"

// URLSet is a concurrency-safe set of URLs. Its fields are unexported so that
// every access goes through Add and is therefore guarded by the mutex.
type URLSet struct {
	content map[string]struct{}
	mu      sync.Mutex
}

// NewURLSet returns an empty, ready-to-use URLSet.
func NewURLSet() *URLSet {
	return &URLSet{
		content: make(map[string]struct{}),
	}
}

// Add inserts url and reports whether it was newly added:
// true means this caller is the first to claim it,
// false means it was already present. The check and the
// insert happen under a single lock, so concurrent callers can never both be told they were first.
func (s *URLSet) Add(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.content[url]; found {
		return false
	}

	s.content[url] = struct{}{}
	return true
}
