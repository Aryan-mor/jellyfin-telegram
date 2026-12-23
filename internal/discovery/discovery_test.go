package discovery

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"testing"
	"time"
)

func start(t *testing.T, listen string) *net.UDPConn {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	s := &Server{ID: "abc", Name: "Kino", Listen: listen, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	go func() {
		defer close(done)
		s.serve(ctx, conn)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	app, err := net.DialUDP("udp4", nil, conn.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	return app
}

func ask(t *testing.T, app *net.UDPConn, text string) map[string]any {
	t.Helper()
	if _, err := app.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := app.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 2048)
	n, err := app.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf[:n], &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAnAppFindsTheServer(t *testing.T) {
	app := start(t, "0.0.0.0:8097")
	if _, err := app.Write([]byte("something else")); err != nil {
		t.Fatal(err)
	}
	got := ask(t, app, "Who is JellyfinServer?")
	if got["Address"] != "http://127.0.0.1:8097" || got["Id"] != "abc" || got["Name"] != "Kino" {
		t.Errorf("answer = %v", got)
	}
	if end, ok := got["EndpointAddress"]; !ok || end != nil {
		t.Errorf("EndpointAddress = %v, %t", end, ok)
	}
}

func TestAFixedAddressIsUsedAsItIs(t *testing.T) {
	if got := ask(t, start(t, "192.168.1.20:8097"), "who is JellyfinServer?"); got["Address"] != "http://192.168.1.20:8097" {
		t.Errorf("answer = %v", got)
	}
}

func TestOnlyTheHomeNetworkIsAnswered(t *testing.T) {
	for address, want := range map[string]bool{
		"192.168.1.4": true, "10.0.0.9": true, "100.101.1.1": true, "::ffff:192.168.1.4": true, "8.8.8.8": false,
	} {
		if got := atHome(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: %t", address, got)
		}
	}
}

func TestReachable(t *testing.T) {
	for listen, want := range map[string]bool{
		"0.0.0.0:8097": true, ":8097": true, "192.168.1.4:8097": true, "127.0.0.1:8097": false, "localhost:8097": false,
	} {
		if got := (&Server{Listen: listen}).Reachable(); got != want {
			t.Errorf("%s: %t", listen, got)
		}
	}
}
