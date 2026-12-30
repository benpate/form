// Package groupie tracks group boundaries while iterating a sorted list,
// reporting when a value differs from the one seen on the previous call.
package groupie

import "reflect"

// Groupie remembers the last value it was shown so that callers can detect
// when a new group begins in an already-sorted sequence.
type Groupie struct {
	lastValue any
}

// New returns an empty Groupie, ready to track group boundaries.
func New() *Groupie {
	return &Groupie{}
}

// Header returns TRUE when value differs from the value seen on the previous
// call, signaling that a new group header should be drawn.
func (g *Groupie) Header(value any) bool {

	// RULE: A nil Groupie remembers nothing, so every value starts a new group
	if g == nil {
		return true
	}

	if isSame(g.lastValue, value) {
		return false
	}

	g.lastValue = value
	return true
}

// isSame returns TRUE if two values are equal, comparing slices, maps, and
// anything that holds one by their contents.
func isSame(a any, b any) bool {

	// RULE: "==" panics on a slice, map, or func, or on a struct that holds one
	if reflect.ValueOf(b).Comparable() {
		return a == b
	}

	return reflect.DeepEqual(a, b)
}
