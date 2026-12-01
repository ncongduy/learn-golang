package main

import (
	"net"
	"testing"
)

func port(t *testing.T, l net.Listener) int {
	t.Helper()
	addr := l.Addr().(*net.TCPAddr)
	if !addr.IP.IsLoopback() {
		t.Errorf("listening on %v, want loopback", addr.IP)
	}
	return addr.Port
}

func TestListenFallsBackWhenPortBusy(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()

	l, err := listen(busy.Addr().String())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	if port(t, l) == port(t, busy) {
		t.Error("listen returned the busy port")
	}
}

func TestListenUsesPreferredWhenFree(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.Addr().String()
	want := port(t, probe)
	probe.Close()

	l, err := listen(addr)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer l.Close()
	if got := port(t, l); got != want {
		t.Errorf("port = %d, want the preferred %d", got, want)
	}
}
