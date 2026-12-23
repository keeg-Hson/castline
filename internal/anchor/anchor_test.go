package anchor

import (
	"testing"
	"time"
)

func TestMint(t *testing.T) {
	x, e := Mint(time.Minute)
	if e != nil || !x.Valid(time.Now()) || len(x.Value) != 64 {
		t.Fatal("mint failed")
	}
	x.Revoked = true
	if x.Valid(time.Now()) {
		t.Fatal("revoked token accepted")
	}
}
