package sender

import (
	"testing"
	"time"

	"saundo/internal/audio/ring"
)

// One Core Audio block can wake the sender before the next callback arrives.
// A 24 ms delay in that callback must not put a hole in the resumed music.
func TestResumeWithOneInputBlock(t *testing.T) {
	for _, rate := range []int{44100, 48000} {
		s := New(nil, Events{}, nil)
		s.SetInputFormat(rate)
		s.ring = ring.New(rate * 2)
		s.paused = true
		s.applyPause(false)
		dst := make([]int16, framesPerPacket*2)
		if n := s.fillFrames(dst); n != 0 {
			t.Fatal("source is still idle")
		}
		block := make([]int16, 512*2)
		for i := range block {
			block[i] = 1234
		}
		s.ring.Push(block)
		fed := 512
		seen := false
		for packet := 0; packet < 3750; packet++ {
			// Batched callbacks at the hardware rate, with a 24 ms stall
			// every two seconds, including immediately after resume.
			due := 512 + packet*framesPerPacket*rate/raopRate
			if packet%250 >= 3 {
				for fed+512 <= due {
					s.ring.Push(block)
					fed += 512
				}
			}
			n := s.fillFrames(dst)
			if n != framesPerPacket {
				t.Fatalf("%d Hz: short packet %d (%d frames)", rate, packet, n)
			}
			for _, v := range dst {
				if v != 0 {
					seen = true
				}
				if seen && v == 0 {
					t.Fatalf("%d Hz: silent gap after onset", rate)
				}
			}
			if packet >= int(DefaultStartCushion/(8*time.Millisecond))+1 && !seen {
				t.Fatal("onset delayed past the cushion")
			}
		}
	}
}
