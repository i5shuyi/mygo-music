package app

import (
	"github.com/egoist/mygo/ui"
	"saundo/musicoutput"
	"strings"
	"testing"
)

// A long receiver name must fit on a single row beside its volume slider.
func TestOutputMenuLongNames(t *testing.T) {
	a := newTestApp()
	names := []string{"办公室", "本机 Mac · Studio Display XDR扬声器", strings.Repeat("客厅扬声器", 12)}
	f := &fakeOutput{}
	for _, name := range names {
		f.snapshot.Receivers = append(f.snapshot.Receivers, musicoutput.Receiver{Key: name, Name: name, Online: true})
		f.Connect(name)
	}
	a.outputMenu = outputMenu{open: true, local: true, backend: f, mix: newOutputMix(nil)}
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Center().Children(func() { a.outputButton(c, white) }) }, 800, 600)
	tt.Frame()
	ref, ok := tt.Find(names[0])
	if !ok {
		t.Fatal("missing receiver")
	}
	for _, name := range names[1:] {
		r, ok := tt.Find(name)
		slider, hasSlider := tt.Find(name + " " + T("Volume"))
		if !ok || !hasSlider || r.H != ref.H || r.X+r.W > slider.X {
			t.Fatalf("device row %v, reference %v, slider %v", r, ref, slider)
		}
	}
}

// The master volume opens beside the output picker even at minimum window width.
func TestPlayerBarOutputControl(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 880, 600)
	tt.Frame()
	output, ok := tt.Find(T("Audio Outputs"))
	if !ok {
		t.Fatal("missing output picker")
	}
	volume, ok := tt.Find(T("Volume"))
	if !ok || volume.X < output.X+output.W || volume.X+volume.W > 880 {
		t.Fatal("master volume does not fit to the right of the output picker")
	}
	tt.Click(T("Volume"))
	if !a.volumeOpen || a.outputMenu.open {
		t.Fatal("volume button did not open its own slider")
	}
}
