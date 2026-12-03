//go:build !linux

package watch

// New is the watcher that suits this system: a poll, until one tells of changes as Linux does.
func New() Watcher { return NewPoll() }
