//go:build !darwin

// Package audio uses the unmodified MyGo output on other platforms.
package audio

import upstream "github.com/egoist/mygo/audio"

type Player = upstream.Player

const LatencyPlayback = upstream.LatencyPlayback

var SetLatency = upstream.SetLatency
var NewPlayer = upstream.NewPlayer
