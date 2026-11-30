// This adapter supplies the player's post-mix samples to the sender.
// It never opens a system capture tap or mutes a hardware endpoint.
package engine

import (
	"path/filepath"
	"sync/atomic"

	"saundo/internal/airplay/creds"
	"saundo/internal/capture"
	"saundo/internal/diagnostics"
	"saundo/internal/receivers"
	"saundo/internal/settings"
)

type PlayerInput struct {
	*Engine
	frames  atomic.Uint64
	logFile *diagnostics.Log
}

type playerSource struct{ input *PlayerInput }

func (s playerSource) Stop() {}
func (s playerSource) Stats() capture.Stats {
	return capture.Stats{Running: true, Rate: 48000, Device: "MyGo Music", OpenSeq: 1, Frames: s.input.frames.Load()}
}

func NewPlayerInput(dir string, changed func(Snapshot)) (*PlayerInput, error) {
	store := settings.NewStoreAt(filepath.Join(dir, "settings.json"))
	err := store.Update(func(s *settings.Settings) {
		s.Name = "MyGo Music"
		s.MuteLocalOnConnect = false
		s.LatencyMode = settings.LatencyCustom
		s.LatencyCustomMS = 1500
		s.LatencyMS = 1500
		s.Lamp.Off = true
	})
	if err != nil {
		return nil, err
	}
	f := diagnostics.New(filepath.Join(dir, "output.log"))
	e := NewWithReceivers(store, creds.NewStoreAt(filepath.Join(dir, "credentials")), receivers.NewStoreAt(filepath.Join(dir, "receivers.json")), f, changed)
	p := &PlayerInput{Engine: e, logFile: f}
	e.captureStartFn = func(capture.Config) (captureSource, error) { return playerSource{p}, nil }
	return p, nil
}

func (p *PlayerInput) Push(samples []int16) {
	p.silence.Push(samples)
	p.frames.Add(uint64(len(samples) / 2))
}
func (p *PlayerInput) Close() { p.Stop(); p.logFile.Close() }
