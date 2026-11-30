package engine

import (
	"testing"

	"saundo/internal/airplay/device"
	"saundo/internal/settings"
)

// A local Mac and HomePods should not pay the delay of a remote Mac receiver.
func TestPlayerRouteLatency(t *testing.T) {
	homePod := plannedMember{auth: memberAuth{airplay2: true, family: device.FamilyHomePod}}
	remoteMac := plannedMember{auth: memberAuth{airplay2: true, family: device.FamilyMac}}
	for _, tc := range []struct {
		name    string
		members []plannedMember
		want    int
	}{
		{"local", nil, 200},
		{"pair", []plannedMember{homePod, homePod}, 200},
		{"remote Mac", []plannedMember{remoteMac}, 1500},
		{"mixed", []plannedMember{homePod, remoteMac}, 1500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sessionPlan{members: tc.members}
			if got := p.presentationLatency(settings.LatencyLowMS); got != tc.want {
				t.Fatalf("presentation latency = %d ms, want %d", got, tc.want)
			}
		})
	}
}
