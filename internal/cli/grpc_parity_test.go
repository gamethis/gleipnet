package cli

import (
	"bytes"
	"context"
	"net"
	"strings"
	"testing"
)

func TestServeGRPCListenFails(t *testing.T) {
	calls := 0
	var errb bytes.Buffer
	e := Env{
		Getenv: func(string) string { return "" },
		Stdin:  strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &errb,
		Listen: func(network, _ string) (net.Listener, error) {
			calls++
			if calls == 2 {
				return nil, net.ErrClosed
			}
			return net.Listen(network, "127.0.0.1:0")
		},
	}
	code := Run(context.Background(), []string{"validator", "serve", "--insecure-http", "--grpc-listen", ":0"}, e)
	if code != ExitPrecondition || !strings.Contains(errb.String(), "listen grpc") {
		t.Fatalf("code %d: %s", code, errb.String())
	}
}

func TestServeGRPCBadTLSStopsBoth(t *testing.T) {
	var errb bytes.Buffer
	e := Env{
		Getenv: func(string) string { return "" },
		Stdin:  strings.NewReader(""), Stdout: &bytes.Buffer{}, Stderr: &errb,
		Listen: func(network, _ string) (net.Listener, error) { return net.Listen(network, "127.0.0.1:0") },
	}
	code := Run(context.Background(), []string{"validator", "serve", "--tls-cert", "/nope.crt", "--tls-key", "/nope.key", "--grpc-listen", ":0"}, e)
	if code != ExitInternal {
		t.Fatalf("code %d: %s", code, errb.String())
	}
}
