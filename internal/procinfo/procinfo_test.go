package procinfo

import (
	"net"
	"os"
	"testing"
)

func TestAliveChecksStartTime(t *testing.T) {
	pid := os.Getpid()
	start, err := StartTime(pid)
	if err != nil {
		t.Fatal(err)
	}
	if !Alive(pid, start) {
		t.Fatal("own process with its real start time should be alive")
	}
	// Same pid, different start time: a reused pid must not count as ours.
	if Alive(pid, start+10_000) {
		t.Fatal("a pid with a different start time was treated as the same process")
	}
	if Alive(0, 0) || Alive(-1, 0) {
		t.Fatal("invalid pids reported alive")
	}
}

func TestListenersSeeOwnPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	ls, err := Listeners()
	if err != nil {
		t.Fatal(err)
	}
	var got *Listener
	for i := range ls {
		if ls[i].Port == port {
			got = &ls[i]
		}
	}
	if got == nil {
		t.Fatalf("port %d not in the listener list", port)
	}
	if !got.Mine || got.PID != os.Getpid() {
		t.Fatalf("own port not attributed to this process: %+v (me=%q)", *got, Me())
	}
	if PortFree(port, ls) {
		t.Fatal("a listening port reported free")
	}
}
