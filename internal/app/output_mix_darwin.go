package app

import (
	"math"
	"sync/atomic"
	"time"
)

// outputMix runs on the same clock as the hardware queue. Send the
// unmodified master mix first; only the local branch gets the local gain
// and delay. A continuous history lets an already-playing display join a
// remote timeline without starting the song or the decoder again.
type outputMix struct {
	push         func([]int16)
	gain         atomic.Uint64
	wireless     atomic.Bool
	latency      atomic.Int64 // presentation latency plus sender's start cushion, in frames
	history      []float32
	cursor       int
	delaySamples int
	quietSamples int
	wire         []int16
}

func newOutputMix(push func([]int16)) *outputMix {
	m := &outputMix{push: push, history: make([]float32, 48000*2*5)}
	m.setGain(1)
	return m
}
func (m *outputMix) setGain(v float64) { m.gain.Store(math.Float64bits(v)) }
func (m *outputMix) setLatency(d time.Duration) {
	m.latency.Store(int64(d) * 48000 / int64(time.Second))
}
func (m *outputMix) Process(samples []float32, queued int) {
	wireless := m.wireless.Load()
	if wireless {
		if cap(m.wire) < len(samples) {
			m.wire = make([]int16, len(samples))
		}
		b := m.wire[:len(samples)]
		for i, v := range samples {
			b[i] = int16(max(-32768, min(32767, float32(32768)*v)))
		}
		m.push(b)
	}
	gain := float32(math.Float64frombits(m.gain.Load()))
	// Hold the local timeline when the last speaker leaves. Jumping straight
	// to the undelayed mix would skip the music still in the delay line.
	if wireless {
		m.quietSamples = 0
		m.delaySamples = 2 * max(0, min(len(m.history)/2-1, int(m.latency.Load())-queued))
	}
	if !wireless && m.delaySamples > 0 {
		for _, v := range samples {
			if v != 0 {
				m.quietSamples = 0
			} else {
				m.quietSamples++
			}
		}
		if m.quietSamples >= m.delaySamples+len(samples) {
			m.delaySamples = 0
			m.quietSamples = 0
		}
	}
	read := (m.cursor + len(m.history) - m.delaySamples) % len(m.history)
	for i, v := range samples {
		m.history[m.cursor] = v
		samples[i] = m.history[read] * gain
		m.cursor++
		if m.cursor == len(m.history) {
			m.cursor = 0
		}
		read++
		if read == len(m.history) {
			read = 0
		}
	}
}
