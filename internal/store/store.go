package store

// Persistence contract; no database driver selected.
type Store interface{ SaveEvent(event string) error }
