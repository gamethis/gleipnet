package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gamethis/gleipnet/internal/testutil"
)

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, env map[string]string, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	e := Env{
		Getenv: func(k string) string { return env[k] },
		Stdin:  strings.NewReader(stdin),
		Stdout: &out, Stderr: &errb,
		Listen: net.Listen,
	}
	code := Run(context.Background(), args, e)
	return result{code, out.String(), errb.String()}
}

func fixturePath(t *testing.T, parts ...string) string {
	return filepath.Join(append([]string{testutil.RepoRoot(t), "testdata", "configs"}, parts...)...)
}

func TestUtilityCommands(t *testing.T) {
	cases := []struct {
		args []string
		code int
		want string
	}{
		{nil, ExitUsage, ""},
		{[]string{"bogus"}, ExitUsage, ""},
		{[]string{"help"}, ExitOK, "Exit codes"},
		{[]string{"version"}, ExitOK, "schema v1"},
		{[]string{"schema"}, ExitOK, `"$defs"`},
		{[]string{"rules"}, ExitOK, "CV3001  L3  error"},
		{[]string{"rules", "--output", "json"}, ExitOK, `"code": "CV1001"`},
		{[]string{"rules", "--output", "xml"}, ExitUsage, ""},
		{[]string{"rules", "--bogus"}, ExitUsage, ""},
		{[]string{"validator"}, ExitUsage, ""},
		{[]string{"validator", "run"}, ExitUsage, ""},
	}
	for _, tc := range cases {
		r := run(t, nil, "", tc.args...)
		if r.code != tc.code || !strings.Contains(r.stdout, tc.want) {
			t.Errorf("%v: exit %d (want %d)\n%s%s", tc.args, r.code, tc.code, r.stdout, r.stderr)
		}
	}
}

// startServe runs "validator serve" and returns its address once listening.
func startServe(t *testing.T, args ...string) (string, context.CancelFunc, chan result) {
	t.Helper()
	addrc := make(chan string, 1)
	var out, errb bytes.Buffer
	e := Env{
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
		code := Run(ctx, append([]string{"validator", "serve"}, args...), e)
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
		if r := <-done; r.code != ExitOK {
			t.Errorf("serve exit %d: %s", r.code, r.stderr)
		}
	}()
	inputs := []string{"mock-estate.yaml", "device-all-options.yaml", "invalid/nxapi-on-iosxe.yaml", "invalid/missing-region.yaml"}
	for _, in := range inputs {
		for _, q := range []struct{ query, flags string }{{"", ""}, {"?region=us-central1&strict=true", "--region us-central1 --strict"}} {
			path := fixturePath(t, strings.Split(in, "/")...)
			args := append([]string{"validate", "-f", path, "--output", "json"}, strings.Fields(q.flags)...)
			cli := run(t, nil, "", args...)
			body, _ := os.ReadFile(path)
			resp, err := http.Post("http://"+addr+"/v1/validate"+q.query, "application/yaml", bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			srv, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if cli.stdout != string(srv) {
				t.Errorf("%s %s: CLI and server differ\nCLI:\n%s\nserver:\n%s", in, q.query, cli.stdout, srv)
			}
			if (cli.code == ExitOK) != (resp.StatusCode == 200) {
				t.Errorf("%s: exit %d vs HTTP %d", in, cli.code, resp.StatusCode)
			}
		}
	}
}

func TestServeTLSAndErrors(t *testing.T) {
	c := testutil.NewCerts(t)
	addr, cancel, done := startServe(t, "--tls-cert", c.ServerCert, "--tls-key", c.ServerKey)
	cancel()
	if r := <-done; r.code != ExitOK || !strings.Contains(r.stderr, `"tls":true`) || addr == "" {
		t.Fatalf("%+v", r)
	}
	r := run(t, nil, "", "validator", "serve")
	if r.code != ExitUsage || !strings.Contains(r.stderr, "TLS is on by default") {
		t.Fatalf("no cert: %+v", r)
	}
	for _, args := range [][]string{{"--bogus"}, {"--model-catalog", "/nope"}} {
		if r := run(t, nil, "", append([]string{"validator", "serve"}, args...)...); r.code != ExitUsage {
			t.Errorf("%v: %+v", args, r)
		}
	}
	var errb bytes.Buffer
	e := Env{Getenv: func(string) string { return "" }, Stdout: io.Discard, Stderr: &errb,
		Listen: func(string, string) (net.Listener, error) { return nil, errors.New("port in use") }}
	if code := Run(context.Background(), []string{"validator", "serve", "--insecure-http"}, e); code != ExitPrecondition {
		t.Fatalf("listen failure: %d", code)
	}
	// A bad certificate makes serve exit on its own, so run it to completion
	// rather than through startServe, which races the exit against the listen.
	errb.Reset()
	e.Listen = func(network, _ string) (net.Listener, error) { return net.Listen(network, "127.0.0.1:0") }
	if code := Run(context.Background(), []string{"validator", "serve", "--tls-cert", "missing", "--tls-key", "missing"}, e); code != ExitInternal {
		t.Fatalf("bad cert: %d %s", code, errb.String())
	}
}

func TestOSEnv(t *testing.T) {
	e := OSEnv()
	if e.Getenv == nil || e.Stdout != os.Stdout || e.Listen == nil {
		t.Fatal("OSEnv incomplete")
	}
}
