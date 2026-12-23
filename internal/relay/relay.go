package relay

import "sync"

// Log holds local application events only.
type Log struct {
	mu     sync.Mutex
	events []string
}

func (l *Log) Append(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}
func (l *Log) Snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.events...)
}
