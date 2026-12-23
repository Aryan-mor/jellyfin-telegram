// Package discovery answers Jellyfin apps that search the home network for a server, so nobody has
// to type an address.
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"strings"
	"time"
)

const (
	// Port is where Jellyfin apps send their question.
	Port = 7359

	question    = "who is jellyfinserver?"
	maxQuestion = 1024
	// errorRest keeps a broken socket from using up a processor.
	errorRest = time.Second
)

// sharedSpace is the address range of mesh VPNs such as Tailscale.
var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

// Server answers with where this service is.
type Server struct {
	// ID and Name are those the media server reports.
	ID, Name string
	// Listen is the address the media server listens on.
	Listen string
	Log    *slog.Logger
}

// Reachable reports whether other devices can use the address the media server listens on.
func (s *Server) Reachable() bool {
	host, _, err := net.SplitHostPort(s.Listen)
	if err != nil || host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}

// Run answers until ctx ends. A port that is taken is an error, for example by a Jellyfin on this
// computer.
func (s *Server) Run(ctx context.Context) error {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: Port})
	if err != nil {
		return err
	}
	s.serve(ctx, conn)
	return nil
}

func (s *Server) serve(ctx context.Context, conn *net.UDPConn) {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	defer conn.Close()
	buf := make([]byte, maxQuestion)
	for {
		n, from, err := conn.ReadFromUDPAddrPort(buf)
		if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			// Windows reports here that an earlier answer reached a closed port. The socket still works.
			s.Log.Debug("cannot read a network search", "err", err)
			select {
			case <-ctx.Done():
			case <-time.After(errorRest):
			}
			continue
		}
		if !strings.Contains(strings.ToLower(string(buf[:n])), question) || !atHome(from.Addr()) {
			continue
		}
		answer, err := s.answer(from)
		if err != nil {
			s.Log.Debug("cannot answer a network search", "err", err)
			continue
		}
		if _, err := conn.WriteToUDPAddrPort(answer, from); err != nil {
			s.Log.Debug("cannot answer a network search", "err", err)
		}
	}
}

// atHome leaves out the internet, where a forged sender would turn the answer on somebody else.
func atHome(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || sharedSpace.Contains(ip)
}

// answer is Jellyfin's ServerDiscoveryInfo.
func (s *Server) answer(to netip.AddrPort) ([]byte, error) {
	address, err := s.address(to)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Address         string
		ID              string `json:"Id"`
		Name            string
		EndpointAddress *string
	}{Address: address, ID: s.ID, Name: s.Name})
}

// address is how the asking device reaches the media server. A computer can be in several networks,
// so it is the address this computer has in the network of that device.
func (s *Server) address(to netip.AddrPort) (string, error) {
	host, port, err := net.SplitHostPort(s.Listen)
	if err != nil {
		return "", err
	}
	if ip := net.ParseIP(host); host != "" && (ip == nil || !ip.IsUnspecified()) {
		return "http://" + net.JoinHostPort(host, port), nil
	}
	// Dialing UDP sends nothing. It only picks the network.
	route, err := net.Dial("udp4", to.String())
	if err != nil {
		return "", err
	}
	defer route.Close()
	local, _, err := net.SplitHostPort(route.LocalAddr().String())
	if err != nil {
		return "", err
	}
	return "http://" + net.JoinHostPort(local, port), nil
}
