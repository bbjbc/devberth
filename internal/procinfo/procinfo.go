// Package procinfo reads listening ports and process details on Linux, macOS and Windows.
package procinfo

import (
	"context"
	"net"
	"os/user"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

// Listener is one listening TCP port.
type Listener struct {
	Port int    `json:"port"`
	Addr string `json:"addr"`
	PID  int    `json:"pid,omitempty"`
	User string `json:"user,omitempty"`
	Mine bool   `json:"mine"`
	Name string `json:"name,omitempty"` // process name, only for our own processes
}

var me = currentUser()

func currentUser() string {
	u, err := user.Current()
	if err != nil {
		return ""
	}
	return u.Username
}

// Me returns the account devberth runs as.
func Me() string { return me }

// Listeners returns every listening TCP port on the machine, one entry per port and process.
func Listeners() ([]Listener, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conns, err := gnet.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, err
	}
	type k struct{ port, pid int }
	seen := map[k]int{}
	var out []Listener
	users := map[int]string{}
	names := map[int]string{}
	uidNames := map[int32]string{}
	for _, c := range conns {
		if c.Status != "LISTEN" {
			continue
		}
		port, pid := int(c.Laddr.Port), int(c.Pid)
		if idx, ok := seen[k{port, pid}]; ok {
			if out[idx].Addr != c.Laddr.IP && isWildcard(c.Laddr.IP) {
				out[idx].Addr = c.Laddr.IP
			}
			continue
		}
		l := Listener{Port: port, Addr: c.Laddr.IP, PID: pid}
		if pid > 0 {
			name, ok := users[pid]
			if !ok {
				if p, err := process.NewProcessWithContext(ctx, int32(pid)); err == nil {
					name, _ = p.UsernameWithContext(ctx)
					if sameUser(name, me) {
						names[pid], _ = p.NameWithContext(ctx)
					}
				}
				users[pid] = name
			}
			l.User = name
		}
		if l.User == "" && len(c.Uids) > 0 {
			uid := c.Uids[0]
			name, ok := uidNames[uid]
			if !ok {
				if u, err := user.LookupId(strconv.Itoa(int(uid))); err == nil {
					name = u.Username
				}
				uidNames[uid] = name
			}
			l.User = name
		}
		l.Mine = l.User != "" && sameUser(l.User, me)
		if l.Mine {
			l.Name = names[pid]
		} else {
			l.PID = 0 // other people's processes: account and port only
		}
		seen[k{port, pid}] = len(out)
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].PID < out[j].PID
	})
	return out, nil
}

func isWildcard(ip string) bool { return ip == "0.0.0.0" || ip == "::" || ip == "*" }

func sameUser(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return strings.EqualFold(a, b) || strings.EqualFold(stripDomain(a), stripDomain(b))
}

func stripDomain(s string) string {
	if i := strings.LastIndexAny(s, `\/`); i >= 0 {
		return s[i+1:]
	}
	return s
}

// StartTime returns a process's start time in milliseconds since the epoch.
// Together with the pid it identifies a process even after the pid gets reused.
func StartTime(pid int) (int64, error) {
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return 0, err
	}
	return p.CreateTime()
}

// Alive reports whether pid is running and started at startMs (within a second).
func Alive(pid int, startMs int64) bool {
	if pid <= 0 {
		return false
	}
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return false
	}
	if running, err := p.IsRunning(); err != nil || !running {
		return false
	}
	// A zombie has exited and only waits to be reaped by its parent.
	if st, err := p.Status(); err == nil && slices.Contains(st, process.Zombie) {
		return false
	}
	if startMs == 0 {
		return true
	}
	t, err := p.CreateTime()
	if err != nil {
		return false
	}
	d := t - startMs
	return d > -1000 && d < 1000
}

// PortFree reports whether nothing listens on the port, checking both the port table
// and an actual bind (the port table can miss sockets owned by other accounts).
func PortFree(port int, listeners []Listener) bool {
	for _, l := range listeners {
		if l.Port == port {
			return false
		}
	}
	for _, addr := range []string{"127.0.0.1", "0.0.0.0"} {
		ln, err := net.Listen("tcp", net.JoinHostPort(addr, strconv.Itoa(port)))
		if err != nil {
			return false
		}
		ln.Close()
	}
	return true
}
