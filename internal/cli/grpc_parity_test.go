package cli

import (
	"bytes"
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
	"github.com/gamethis/gleipnet/internal/output"
	"github.com/gamethis/gleipnet/internal/validatorsvc"
)

// startServeBoth runs validator serve with HTTP and gRPC listeners and
// returns the gRPC address.
func startServeBoth(t *testing.T, args ...string) (string, context.CancelFunc, chan result) {
	t.Helper()
	addrs := make(chan string, 2)
	var out, errb bytes.Buffer
	e := Env{
		Getenv: func(string) string { return "" },
		Stdin:  strings.NewReader(""), Stdout: &out, Stderr: &errb,
		Listen: func(network, _ string) (net.Listener, error) {
			ln, err := net.Listen(network, "127.0.0.1:0")
			if err == nil {
				addrs <- ln.Addr().String()
			}
			return ln, err
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan result, 1)
	go func() {
		code := Run(ctx, append([]string{"validator", "serve", "--grpc-listen", "127.0.0.1:0"}, args...), e)
		done <- result{code, out.String(), errb.String()}
	}()
	var got []string
	for len(got) < 2 {
		select {
		case a := <-addrs:
			got = append(got, a)
		case r := <-done:
			t.Fatalf("serve exited early: %+v", r)
		case <-time.After(10 * time.Second):
			t.Fatal("serve did not start")
		}
	}
	return got[1], cancel, done
}

// TestGRPCParity checks that the CLI and the gRPC API give byte-identical
// JSON reports for the same input and options (ADR-0002, ADR-0013).
func TestGRPCParity(t *testing.T) {
	addr, cancel, done := startServeBoth(t, "--insecure-http")
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	client := validatorv1.NewValidatorServiceClient(conn)
	inputs := []string{"mock-estate.yaml", "device-all-options.yaml", "invalid/nxapi-on-iosxe.yaml", "invalid/missing-region.yaml"}
	for _, in := range inputs {
		for _, o := range []struct {
			region string
			strict bool
			flags  []string
		}{{"", false, nil}, {"us-central1", true, []string{"--region", "us-central1", "--strict"}}} {
			path := fixturePath(t, strings.Split(in, "/")...)
			cli := run(t, nil, "", append([]string{"validate", "-f", path, "--output", "json"}, o.flags...)...)
			doc, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Validate(context.Background(), &validatorv1.ValidateRequest{Document: doc, Region: o.region, Strict: o.strict})
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := output.Render(&buf, validatorsvc.ReportFromProto(resp.GetReport()), "json"); err != nil {
				t.Fatal(err)
			}
			if cli.stdout != buf.String() {
				t.Errorf("%s %v: CLI and gRPC differ\nCLI:\n%s\ngRPC:\n%s", in, o.flags, cli.stdout, buf.String())
			}
			if (cli.code == ExitOK) != resp.GetReport().GetValid() {
				t.Errorf("%s: exit %d vs valid %v", in, cli.code, resp.GetReport().GetValid())
			}
		}
	}
	_ = conn.Close()
	cancel()
	if r := <-done; r.code != ExitOK {
		t.Errorf("serve exit %d: %s", r.code, r.stderr)
	}
}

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
