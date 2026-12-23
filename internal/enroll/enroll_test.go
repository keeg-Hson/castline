package enroll

import (
	"anchor.example.com/anchor/internal/anchor"
	"testing"
	"time"
)

func TestReplay(t *testing.T) {
	x, _ := anchor.Mint(time.Minute)
	var g Guard
	if g.Consume(x, false) || !g.Consume(x, true) || g.Consume(x, true) {
		t.Fatal("consent/replay check failed")
	}
}
