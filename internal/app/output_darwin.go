package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/playbackaudio"
	"saundo/musicoutput"
)

const outputButtonSpace = 32 + 4

var iconOutputs = strokeIcon(`<path d="M3 15V5h18v10M12 13l6 7H6z"/>`)

type outputBackend interface {
	Snapshot() musicoutput.Snapshot
	Connect(string)
	SetReceiverAutoConnect(string, bool)
	DisconnectTarget(string)
	SetTargetVolume(string, float64)
	SetReceiverPassword(string, string)
	SubmitPIN(string)
	Close()
}
type outputMenu struct {
	activate  func()
	localName string
	open      bool
	local     bool
	volume    float64
	backend   outputBackend
	mix       *outputMix
	errorText string
	secret    string
}

func (m *outputMenu) discover(prefs *settings) {
	if m.backend != nil {
		return
	}
	m.local, m.volume = !prefs.LocalOutputOff, 1
	if prefs.LocalOutputVolume != nil {
		m.volume = max(0, min(1, *prefs.LocalOutputVolume))
	}
	mix := newOutputMix(nil)
	backend, err := musicoutput.New(userDataDir("airplay"), func(s musicoutput.Snapshot) {
		mix.setLatency(time.Duration(s.LatencyMS)*time.Millisecond + musicoutput.StartCushion)
		mix.wireless.Store(len(s.ActiveTargets) > 0)
		audio.SetWirelessClock(s.State.String() == "streaming")
	})
	if err != nil {
		m.errorText = err.Error()
		return
	}
	if m.local {
		mix.setGain(m.volume)
	} else {
		mix.setGain(0)
	}
	mix.push = backend.Push
	m.errorText = ""
	m.backend, m.mix = backend, mix
	backend.StartDiscovery()
	m.activate = func() {
		audio.SetOutputProcessor(mix)
		backend.Start()
	}
	for _, r := range backend.Snapshot().Receivers {
		if r.AutoConnect {
			m.activate()
			m.activate = nil
			return
		}
	}
	if !m.local || m.volume != 1 {
		audio.SetOutputProcessor(mix)
	}
}
func (m *outputMenu) close() {
	if m.backend != nil {
		audio.SetOutputProcessor(nil)
		m.backend.Close()
		audio.SetWirelessClock(false)
		m.backend = nil
		m.activate = nil
	}
}

func (a *app) outputButton(c *ui.Context, color ui.Color) {
	m := &a.outputMenu
	b := iconButton(c.Key("output-devices"), iconOutputs, 16, color, T("Audio Outputs"))
	if b.Clicked() {
		m.open = !m.open
		if m.open {
			if m.backend == nil {
				m.discover(&a.settings)
			}
			if m.activate != nil {
				m.activate()
				m.activate = nil
			}
			m.localName = musicoutput.LocalDeviceName()
		}
	}
	pop := popoverColors(a.pal.dark)
	ui.PopoverBase(c.Key("output-menu"), b, &m.open, func(panel ui.Element) {
		panel.AttachTo(b, ui.AnchorTop, ui.AnchorBottom).Width(420).Padding(12).Gap(8).Radius(12).Background(pop.fill).Border(0.5, pop.edge).Label(T("Audio Outputs"))
		ui.Text(c, T("Audio Outputs")).FontWeight(600).TextColor(a.pal.text)
		if m.backend == nil {
			ui.Text(c, m.errorText)
			return
		}
		if a.pl != nil && a.pl.PlaysElsewhere() {
			ui.Text(c, T("This source controls playback on another device.")).TextColor(a.pal.muted)
		}
		snap := m.backend.Snapshot()
		c.After(400 * time.Millisecond)
		row := func(key, name string, selected bool, vol float64, disabled bool, toggle func(bool), volume func(float64)) {
			rc := c.Key(key)
			ui.Row(rc).AlignItems(ui.Center).Gap(8).Children(func() {
				check := ui.Checkbox(rc.Key("selected"), &selected, "").Grow(1).MinWidth(0).Disabled(disabled).Label(name).Tooltip(name)
				check.Children(func() {
					ui.Text(rc, name).MinWidth(0).MaxLines(1)
				})
				if check.Changed() {
					toggle(selected)
				}
				if selected && ui.Slider(rc.Key("gain"), &vol, 0, 100).Width(84).Shrink(0).Label(name+" "+T("Volume")).Changed() {
					volume(vol)
				}
			})
		}
		localLabel := T("This Mac")
		if m.localName != "" {
			localLabel += " · " + m.localName
		}
		row("computer", localLabel, m.local, m.volume*100, false, func(on bool) {
			m.local = on
			a.settings.LocalOutputOff = !on
			a.settings.save()
			if on {
				m.mix.setGain(m.volume)
			} else {
				m.mix.setGain(0)
			}
		}, func(v float64) {
			m.volume = v / 100
			a.settings.LocalOutputVolume = &m.volume
			a.settings.save()
			m.mix.setGain(m.volume)
		})
		count := 0
		for _, r := range snap.Receivers {
			if r.Hidden || r.Local {
				continue
			}
			count++
			on := snap.Active(r.Key) || r.AutoConnect
			vol := r.Volume
			if t, ok := snap.Target(r.Key); ok {
				vol = t.Volume
			}
			row(r.Key, r.Name, on, vol, !on && (!r.Online || r.Invalid), func(selected bool) {
				m.backend.SetReceiverAutoConnect(r.Key, selected)
				if selected {
					m.backend.Connect(r.Key)
				} else {
					m.backend.DisconnectTarget(r.Key)
				}
			}, func(v float64) { m.backend.SetTargetVolume(r.Key, v) })
		}
		if count == 0 {
			ui.Text(c, T("Looking for AirPlay speakers…")).TextColor(a.pal.muted)
		}
		if len(snap.ActiveTargets) > 0 && snap.State.String() != "streaming" && snap.Error == "" && !snap.TakenOver {
			ui.Text(c, T("Connecting to AirPlay…")).TextColor(a.pal.muted)
		}
		if snap.Error != "" {
			message := snap.Error
			switch snap.ErrorKey {
			case "clockPortsBusy":
				message = T("AirPlay clock ports are in use. End the other AirPlay session, then retry.")
			case "sessionOpen":
				if len(snap.ErrorArgs) > 0 {
					message = snap.ErrorArgs[0]
				}
			case "reconnectStopped":
				message = T("AirPlay could not reconnect.")
			}
			ui.Text(c, message).TextColor(a.pal.accent)
			if len(snap.ActiveTargets) > 0 && snap.State.String() == "idle" && ui.Button(c.Key("retry-output"), T("Retry")).Clicked() {
				m.backend.Connect(snap.ActiveTargets[0])
			}
		}
		if snap.PasswordRequired || snap.PinRequired {
			ui.TextInput(c.Key("route-secret"), &m.secret).Password().Label(T("AirPlay password or PIN"))
			if ui.Button(c.Key("pair"), T("Connect")).Disabled(m.secret == "").Clicked() {
				if snap.PinRequired {
					m.backend.SubmitPIN(m.secret)
				} else {
					m.backend.SetReceiverPassword(snap.PasswordDeviceID, m.secret)
					target := snap.PasswordTargetID
					if target == "" {
						target = snap.PasswordDeviceID
					}
					m.backend.Connect(target)
				}
				m.secret = ""
			}
		} else {
			m.secret = ""
		}
	})
}
