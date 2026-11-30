package engine

import (
	"slices"
	"testing"

	"saundo/internal/audio/ring"
)

// A quiet block after the first audible one belongs to the new music even
// when the engine has not yet polled the meter to restart the network pacer.
func TestResumeKeepsQuietBlocksAfterOnset(t *testing.T) {
	r := ring.New(64)
	m := newSilenceMeter(r, nil)
	m.SetPaused(true)
	for _, b := range [][]int16{{0, 0}, {300, 300}, {0, 0}, {-300, -300}} {
		m.Push(b)
	}
	dst := make([]int16, 8)
	n := r.Pop(dst)
	if !slices.Equal(dst[:n], []int16{300, 300, 0, 0, -300, -300}) {
		t.Fatalf("resumed audio: %v", dst[:n])
	}
}
