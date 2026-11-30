// Package musicoutput adapts saundo's receiver registry and sender for an
// application that already has its own decoded stereo PCM.
package musicoutput

import (
	"saundo/internal/airplay/sender"
	"saundo/internal/capture"
	"saundo/internal/engine"
	"saundo/internal/receivers"
)

const StartCushion = sender.DefaultStartCushion

type Output = engine.PlayerInput
type Snapshot = engine.Snapshot

type Receiver = receivers.View

var New = engine.NewPlayerInput

func LocalDeviceName() string {
	d, err := capture.DefaultEndpoint()
	if err != nil {
		return ""
	}
	return d.Name
}
