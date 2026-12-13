package engine

import (
	"encoding/json"
	"testing"

	"github.com/bbjbc/devberth/internal/discover"
	"github.com/bbjbc/devberth/internal/procinfo"
	"github.com/bbjbc/devberth/internal/supervisor"
)

// The screen reads freePorts[0]; a null there blanked the whole page.
func TestFreePortsIsNeverNull(t *testing.T) {
	running := []*supervisor.Unit{{Spec: supervisor.Spec{Port: 5310}, Alive: true}}
	cases := map[string]struct {
		app   discover.App
		units []*supervisor.Unit
		want  string
	}{
		"pinned port taken by its own server": {discover.App{Ports: [2]int{5310, 5310}}, running, "[]"},
		"no port range":                       {discover.App{}, nil, "[]"},
		"free ports":                          {discover.App{Ports: [2]int{5310, 5312}}, running, "[5311,5312]"},
	}
	for name, c := range cases {
		b, err := json.Marshal(FreePorts(&c.app, []procinfo.Listener{}, c.units))
		if err != nil || string(b) != c.want {
			t.Errorf("%s: got %s, want %s", name, b, c.want)
		}
	}
}
