package wg

// Mock records no peers and changes no network state.
type Mock struct{}

func (Mock) Available() bool { return false }
