package goi2pbrowser

import (
	"net"
	"testing"
	"time"

	"github.com/go-i2p/go-i2ptunnel-config/i2pconv"
	i2ptunnel "github.com/go-i2p/go-i2ptunnel/lib/core"
	"github.com/go-i2p/go-i2ptunnel/lib/embedding"
	httpclient "github.com/go-i2p/go-i2ptunnel/lib/http/client"
)

// TestStartReturns verifies that Start returns once the proxy listens, since
// Firefox is only opened after that.
func TestStartReturns(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().(*net.TCPAddr)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	tunnel, err := embedding.Wrap(&httpclient.HTTPClient{TunnelBase: i2ptunnel.TunnelBase{
		TunnelConfig: i2pconv.TunnelConfig{Interface: "127.0.0.1", Port: address.Port},
	}})
	if err != nil {
		t.Fatal(err)
	}
	browser := &I2PBrowser{Tunnel: tunnel}
	started := make(chan error, 1)
	go func() { started <- browser.Start() }()

	select {
	case err := <-started:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Start did not return")
	}
	conn, err := net.DialTimeout("tcp", address.String(), time.Second)
	if err != nil {
		t.Fatalf("proxy does not listen: %v", err)
	}
	_ = conn.Close()
}
