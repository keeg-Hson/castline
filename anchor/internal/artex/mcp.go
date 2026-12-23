package artex

import "context"

// Read-only contract; no endpoint or credentials assumed.
type Reader interface {
	Read(ctx context.Context) ([]byte, error)
}
