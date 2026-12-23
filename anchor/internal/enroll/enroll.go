package enroll

import (
	"anchor.example.com/anchor/internal/anchor"
	"sync"
	"time"
)

// Guard is an in-memory, single-process demonstration only.
type Guard struct {
	mu   sync.Mutex
	used map[string]bool
}

func (g *Guard) Consume(t anchor.Token, consent bool) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !consent || !t.Valid(time.Now()) || g.used[t.Value] {
		return false
	}
	if g.used == nil {
		g.used = make(map[string]bool)
	}
	g.used[t.Value] = true
	return true
}
