//go:build !race

package osutiltest

// RaceChild does nothing without the race detector.
func RaceChild() {}
