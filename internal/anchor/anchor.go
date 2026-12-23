package anchor

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Token struct {
	Value   string
	Expires time.Time
	Revoked bool
}

func Mint(ttl time.Duration) (Token, error) {
	var b [32]byte
	_, err := rand.Read(b[:])
	if err != nil {
		return Token{}, err
	}
	return Token{Value: hex.EncodeToString(b[:]), Expires: time.Now().Add(ttl)}, nil
}
func (t Token) Valid(now time.Time) bool { return t.Value != "" && !t.Revoked && now.Before(t.Expires) }
