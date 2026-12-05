//go:build with_wireguard && with_gvisor

package box_test

import (
	"context"
	"net/netip"
	"runtime"
	"strings"
	"testing"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/json/badoption"
)

// gVisor starts these per-CPU TCP processors when the WireGuard endpoint
// constructor builds its stack, before any start stage runs.
func stackProcessors() int {
	buf := make([]byte, 1<<22)
	return strings.Count(string(buf[:runtime.Stack(buf, true)]), "tcp.(*processor).start")
}

func waitProcessors(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for stackProcessors() != want {
		if time.Now().After(deadline) {
			t.Fatalf("gVisor TCP processors = %d, want %d", stackProcessors(), want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func wireGuardOptions(outbounds ...option.Outbound) option.Options {
	return option.Options{
		Log: &option.LogOptions{Disabled: true},
		Endpoints: []option.Endpoint{{
			Type: "wireguard",
			Tag:  "wg",
			Options: &option.WireGuardEndpointOptions{
				Address:    badoption.Listable[netip.Prefix]{netip.MustParsePrefix("10.0.0.2/32")},
				PrivateKey: "aGVsbG8taGVsbG8taGVsbG8taGVsbG8taGVsbG8tMDA=",
				Peers: []option.WireGuardPeer{{
					Address:    "127.0.0.1",
					Port:       9,
					PublicKey:  "d29ybGQtd29ybGQtd29ybGQtd29ybGQtd29ybGQtMDA=",
					AllowedIPs: badoption.Listable[netip.Prefix]{netip.MustParsePrefix("0.0.0.0/0")},
				}},
			},
		}},
		Outbounds: outbounds,
	}
}

func TestCloseReleasesConstructedEndpoints(t *testing.T) {
	base := stackProcessors()
	newBox := func(options option.Options) (*box.Box, error) {
		return box.New(box.Options{Context: include.Context(context.Background()), Options: options})
	}

	t.Run("never started", func(t *testing.T) {
		instance, err := newBox(wireGuardOptions())
		if err != nil {
			t.Fatal(err)
		}
		if stackProcessors() == base {
			t.Fatal("constructor no longer builds a stack; this test needs another probe")
		}
		if err := instance.Close(); err != nil {
			t.Fatal(err)
		}
		waitProcessors(t, base)
	})

	t.Run("constructor error", func(t *testing.T) {
		_, err := newBox(wireGuardOptions(option.Outbound{Type: "selector", Tag: "broken",
			Options: &option.SelectorOutboundOptions{}}))
		if err == nil {
			t.Fatal("box accepted a selector without outbounds")
		}
		waitProcessors(t, base)
	})

	t.Run("started", func(t *testing.T) {
		instance, err := newBox(wireGuardOptions())
		if err != nil {
			t.Fatal(err)
		}
		if err := instance.Start(); err != nil {
			t.Fatal(err)
		}
		// The scope closes the endpoint first; CloseConstructed must be a no-op.
		if err := instance.Close(); err != nil {
			t.Fatal(err)
		}
		waitProcessors(t, base)
	})
}
