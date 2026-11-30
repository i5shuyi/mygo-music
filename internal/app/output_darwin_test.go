package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"saundo/musicoutput"
)

type fakeOutput struct {
	snapshot  musicoutput.Snapshot
	volumeKey string
	volume    float64
}

func (f *fakeOutput) Snapshot() musicoutput.Snapshot { return f.snapshot }
func (f *fakeOutput) SetReceiverAutoConnect(k string, on bool) {
	for i := range f.snapshot.Receivers {
		if f.snapshot.Receivers[i].Key == k {
			f.snapshot.Receivers[i].AutoConnect = on
		}
	}
}
func (f *fakeOutput) Connect(k string) {
	f.snapshot.ActiveTargets = append(f.snapshot.ActiveTargets, k)
}
func (f *fakeOutput) DisconnectTarget(k string) {
	f.snapshot.ActiveTargets = slices.DeleteFunc(f.snapshot.ActiveTargets, func(v string) bool { return v == k })
}
func (f *fakeOutput) SetTargetVolume(key string, v float64) { f.volumeKey, f.volume = key, v }
func (*fakeOutput) SetReceiverPassword(string, string)      {}
func (*fakeOutput) SubmitPIN(string)                        {}
func (*fakeOutput) Close()                                  {}

// Selecting a receiver must leave the local output enabled, and toggling either
// row off must preserve the other route.
func TestOutputMenuKeepsOtherDevices(t *testing.T) {
	a := newTestApp()
	f := &fakeOutput{snapshot: musicoutput.Snapshot{Receivers: []musicoutput.Receiver{{Key: "speaker", Name: "Office", Online: true}}}}
	a.outputMenu = outputMenu{local: true, volume: 1, backend: f, mix: newOutputMix(nil)}
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Center().Children(func() { a.outputButton(c, white) }) }, 800, 600)
	tt.Click("Audio Outputs")
	tt.Click("Office")
	if !a.outputMenu.local || !f.snapshot.Active("speaker") || !f.snapshot.Receivers[0].AutoConnect {
		t.Fatal("adding a speaker replaced the local route")
	}
	localLabel := T("This Mac")
	if a.outputMenu.localName != "" {
		localLabel += " · " + a.outputMenu.localName
	}
	tt.Click("Office Volume")
	if f.volumeKey != "speaker" || f.volume <= 0 || a.outputMenu.volume != 1 {
		t.Fatal("changing receiver volume did not address just that receiver")
	}
	tt.Click(localLabel)
	if a.outputMenu.local || !a.settings.LocalOutputOff || !f.snapshot.Active("speaker") {
		t.Fatal("turning off local changed the wireless route")
	}
	tt.Click(localLabel)
	tt.Click("Office")
	if !a.outputMenu.local || a.settings.LocalOutputOff || f.snapshot.Active("speaker") || f.snapshot.Receivers[0].AutoConnect {
		t.Fatal("removing the speaker changed the local route")
	}
}

// Local latency and volume apply after fanout, so muting the display cannot
// silence the HomePod or shift the samples delivered to it.
func TestOutputMixIndependentSignals(t *testing.T) {
	var received []int16
	m := newOutputMix(func(p []int16) { received = append(received, p...) })
	m.setLatency(time.Millisecond)
	m.wireless.Store(true)
	m.setGain(.5)
	block := make([]float32, 120)
	block[0], block[1] = .5, -.5
	m.Process(block, 8)
	if block[80] != .25 || block[81] != -.25 || block[0] != 0 || received[0] != 16384 || received[1] != -16384 {
		t.Fatal("incorrect delayed local signal or wireless PCM")
	}
	m.setGain(0)
	block[0] = .25
	m.Process(block, 8)
	if received[120] != 8192 || block[80] != 0 {
		t.Fatal("local mute changed the network signal")
	}
}

// Disconnecting the HomePod mid-block must play the rest of the buffered
// local signal, without jumping ahead to the newly decoded samples.
func TestOutputMixDisconnectKeepsLocalTimeline(t *testing.T) {
	m := newOutputMix(func([]int16) {})
	m.setLatency(time.Millisecond)
	m.wireless.Store(true)
	block := make([]float32, 96)
	block[len(block)-2] = .75
	m.Process(block, 0)
	m.wireless.Store(false)
	next := make([]float32, 96)
	m.Process(next, 0)
	if next[len(next)-2] != .75 {
		t.Fatal("last receiver disconnected and dropped buffered local audio")
	}
}

// A clock-port conflict offers a retry of the selected group instead of leaving a connecting spinner.
func TestOutputMenuRetriesClockConflict(t *testing.T) {
	a := newTestApp()
	f := &fakeOutput{snapshot: musicoutput.Snapshot{ActiveTargets: []string{"office"}, Error: "clockPortsBusy", ErrorKey: "clockPortsBusy"}}
	a.outputMenu = outputMenu{open: true, local: true, backend: f, mix: newOutputMix(nil)}
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Center().Children(func() { a.outputButton(c, white) }) }, 800, 600)
	tt.Frame()
	if tt.HasText(T("Connecting to AirPlay…")) {
		t.Fatal("showing a pending connection for a failed session")
	}
	tt.Click(T("Retry"))
	if !slices.Equal(f.snapshot.ActiveTargets, []string{"office", "office"}) {
		t.Fatal("did not retry the requested target")
	}
}
