package clitest

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gamethis/gleipnet/internal/cli"
)

// startServe runs "validator serve" and returns its address once listening.
func startServe(t *testing.T, args ...string) (string, context.CancelFunc, chan result) {
	t.Helper()
	addrc := make(chan string, 1)
	var out, errb bytes.Buffer
	e := cli.Env{
		Getenv: func(string) string { return "" },
		Stdin:  strings.NewReader(""), Stdout: &out, Stderr: &errb,
		Listen: func(network, _ string) (net.Listener, error) {
			ln, err := net.Listen(network, "127.0.0.1:0")
			if err == nil {
				addrc <- ln.Addr().String()
			}
			return ln, err
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan result, 1)
	go func() {
		code := cli.Run(ctx, append([]string{"validator", "serve"}, args...), e)
		done <- result{code, out.String(), errb.String()}
	}()
	select {
	case a := <-addrc:
		return a, cancel, done
	case r := <-done:
		t.Fatalf("serve exited early: %+v", r)
	case <-time.After(10 * time.Second):
		t.Fatal("serve did not start")
	}
	return "", cancel, done
}

// TestParity checks that the CLI and the server give byte-identical JSON
// reports for the same input and options.
func TestParity(t *testing.T) {
	addr, cancel, done := startServe(t, "--insecure-http")
	defer func() {
		cancel()
		if r := <-done; r.code != cli.ExitOK {
			t.Errorf("serve exit %d: %s", r.code, r.stderr)
		}
	}()
	inputs := []string{"mock-estate.yaml", "device-all-options.yaml", "invalid/nxapi-on-iosxe.yaml", "invalid/missing-region.yaml"}
	for _, in := range inputs {
		for _, q := range []struct{ query, flags string }{{"", ""}, {"?region=us-central1&strict=true", "--region us-central1 --strict"}} {
			path := fixturePath(t, strings.Split(in, "/")...)
			args := append([]string{"validate", "-f", path, "--output", "json"}, strings.Fields(q.flags)...)
			viaCLI := run(t, nil, "", args...)
			body, _ := os.ReadFile(path)
			resp, err := http.Post("http://"+addr+"/v1/validate"+q.query, "application/yaml", bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			srv, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if viaCLI.stdout != string(srv) {
				t.Errorf("%s %s: CLI and server differ\nCLI:\n%s\nserver:\n%s", in, q.query, viaCLI.stdout, srv)
			}
			if (viaCLI.code == cli.ExitOK) != (resp.StatusCode == 200) {
				t.Errorf("%s: exit %d vs HTTP %d", in, viaCLI.code, resp.StatusCode)
			}
		}
	}
}
