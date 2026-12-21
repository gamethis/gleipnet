package acceptance

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
	"github.com/gamethis/gleipnet/internal/testutil"
)

// The generated client stub is the gRPC contract (proto/gleipnet/validator/v1),
// so using it keeps these tests black box: they talk to the running binary.

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

type server struct {
	cmd    *exec.Cmd
	stderr *lockedBuffer
	grpc   string
}

// serveGRPC starts "gleip validator serve" with HTTP and gRPC listeners.
// env adds GLEIP_* settings. It waits until the gRPC port accepts connections.
func serveGRPC(t *testing.T, env []string, extra ...string) *server {
	t.Helper()
	s := &server{stderr: &lockedBuffer{}, grpc: freeAddr(t)}
	args := append([]string{"validator", "serve", "--listen", freeAddr(t), "--grpc-listen", s.grpc}, extra...)
	s.cmd = exec.Command(bin, args...)
	s.cmd.Dir = repoRoot()
	s.cmd.Env = append(cleanEnv(), env...)
	s.cmd.Stderr = s.stderr
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s.cmd.ProcessState == nil {
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
		}
	})
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := net.Dial("tcp", s.grpc); err == nil {
			_ = c.Close()
			return s
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("gRPC did not start: %s", s.stderr.String())
	return nil
}

func cleanEnv() []string {
	var out []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GLEIP_") {
			out = append(out, e)
		}
	}
	return out
}

func client(t *testing.T, addr string, creds credentials.TransportCredentials) validatorv1.ValidatorServiceClient {
	t.Helper()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(creds))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return validatorv1.NewValidatorServiceClient(conn)
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func plain(t *testing.T) validatorv1.ValidatorServiceClient {
	s := serveGRPC(t, nil, "--insecure-http")
	return client(t, s.grpc, insecure.NewCredentials())
}

// sameReport compares a gRPC report with the CLI's JSON report, field by field.
func sameReport(t *testing.T, name string, cli report, g *validatorv1.Report) {
	t.Helper()
	if cli.Valid != g.GetValid() || cli.Errors != int(g.GetErrors()) || cli.Warnings != int(g.GetWarnings()) {
		t.Errorf("%s: CLI valid/errors/warnings %v/%d/%d, gRPC %v/%d/%d", name,
			cli.Valid, cli.Errors, cli.Warnings, g.GetValid(), g.GetErrors(), g.GetWarnings())
	}
	if len(cli.Devices) != len(g.GetDevices()) {
		t.Fatalf("%s: %d devices vs %d", name, len(cli.Devices), len(g.GetDevices()))
	}
	for i, d := range g.GetDevices() {
		c := cli.Devices[i]
		if c.Device != d.GetDevice() || c.InScope != d.GetInScope() || c.Hash != d.GetResolvedSha256() {
			t.Errorf("%s: device %d differs: CLI %+v gRPC %v", name, i, c, d)
		}
	}
	if len(cli.Issues) != len(g.GetIssues()) {
		t.Fatalf("%s: %d issues vs %d", name, len(cli.Issues), len(g.GetIssues()))
	}
	for i, is := range g.GetIssues() {
		c := cli.Issues[i]
		if c.Code != is.GetCode() || c.Path != is.GetPath() || c.Severity != is.GetSeverity() || c.Device != is.GetDevice() || c.Message != is.GetMessage() {
			t.Errorf("%s: issue %d differs: CLI %+v gRPC %v", name, i, c, is)
		}
	}
}

func TestACCVAL009(t *testing.T) {
	c := plain(t)
	files := []string{fixture("mock-estate.yaml"), fixture("device-all-options.yaml")}
	invalid, _ := filepath.Glob(fixture("invalid", "*.yaml"))
	for _, f := range append(files, invalid...) {
		doc, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range []struct {
			region string
			strict bool
			flags  []string
		}{{"", false, nil}, {"us-central1", true, []string{"--region", "us-central1", "--strict"}}} {
			cli, r := validateJSON(t, f, o.flags...)
			resp, err := c.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc, Region: o.region, Strict: o.strict})
			if err != nil {
				t.Fatalf("%s: %v", filepath.Base(f), err)
			}
			sameReport(t, filepath.Base(f)+" "+strings.Join(o.flags, " "), cli, resp.GetReport())
			if (r.code == 0) != resp.GetReport().GetValid() {
				t.Errorf("%s: exit %d vs valid %v", filepath.Base(f), r.code, resp.GetReport().GetValid())
			}
		}
	}
}

func TestACCVAL010(t *testing.T) {
	c := plain(t)
	resp, err := c.ListRules(ctx(t), &validatorv1.ListRulesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	r := run(t, nil, "rules", "--output", "json")
	var cli []struct {
		Code     string `json:"code"`
		Layer    int    `json:"layer"`
		Severity string `json:"severity"`
		Summary  string `json:"summary"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &cli); err != nil {
		t.Fatalf("gleip rules --output json: %v\n%s", err, r.stdout)
	}
	if len(cli) != len(resp.GetRules()) || len(cli) == 0 {
		t.Fatalf("CLI %d rules, gRPC %d", len(cli), len(resp.GetRules()))
	}
	for i, g := range resp.GetRules() {
		if c := cli[i]; c.Code != g.GetCode() || c.Layer != int(g.GetLayer()) || c.Severity != g.GetSeverity() || c.Summary != g.GetSummary() {
			t.Errorf("rule %d: CLI %+v gRPC %v", i, c, g)
		}
	}
}

func TestACCVAL011(t *testing.T) {
	c := plain(t)
	for name, doc := range map[string]string{"syntax error": "a: [", "empty": "", "not a ConfigSet": "kind: Other\n"} {
		resp, err := c.Validate(ctx(t), &validatorv1.ValidateRequest{Document: []byte(doc)})
		if err != nil {
			t.Errorf("%s: RPC error %v, want a report with valid false", name, err)
			continue
		}
		if resp.GetReport().GetValid() || len(resp.GetReport().GetIssues()) == 0 ||
			!strings.HasPrefix(resp.GetReport().GetIssues()[0].GetCode(), "CV1") {
			t.Errorf("%s: want valid false with a CV1xxx issue, got %v", name, resp.GetReport())
		}
	}
}

func TestACCVAL012(t *testing.T) {
	s := serveGRPC(t, []string{"GLEIP_VALIDATOR_MAX_BODY_BYTES=4096"}, "--insecure-http")
	c := client(t, s.grpc, insecure.NewCredentials())
	small := bytes.Repeat([]byte("#"), 4096)
	if _, err := c.Validate(ctx(t), &validatorv1.ValidateRequest{Document: small}); err != nil {
		t.Errorf("document at the limit: %v", err)
	}
	_, err := c.Validate(ctx(t), &validatorv1.ValidateRequest{Document: append(small, '#')})
	if status.Code(err) != codes.ResourceExhausted {
		t.Errorf("one byte over the limit: %v, want ResourceExhausted", err)
	}
}

func TestACCVAL013(t *testing.T) {
	certs := testutil.NewCerts(t)
	s := serveGRPC(t, nil, "--tls-cert", certs.ServerCert, "--tls-key", certs.ServerKey)
	doc, _ := os.ReadFile(fixture("mock-estate.yaml"))
	trusted := client(t, s.grpc, credentials.NewTLS(&tls.Config{RootCAs: certs.Pool, MinVersion: tls.VersionTLS12}))
	if _, err := trusted.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc}); err != nil {
		t.Errorf("client trusting the CA: %v", err)
	}
	untrusted := client(t, s.grpc, credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12}))
	if _, err := untrusted.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc}); err == nil {
		t.Error("client that does not trust the server certificate was accepted; certificates must be verified")
	}
	plaintext := client(t, s.grpc, insecure.NewCredentials())
	if _, err := plaintext.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc}); err == nil {
		t.Error("plaintext client reached a TLS server")
	}
	if strings.Contains(s.stderr.String(), "without TLS") {
		t.Error("TLS server logged a plaintext warning")
	}
}

func TestACCVAL014(t *testing.T) {
	certs := testutil.NewCerts(t)
	s := serveGRPC(t, nil, "--tls-cert", certs.ServerCert, "--tls-key", certs.ServerKey, "--client-ca", certs.CA)
	doc, _ := os.ReadFile(fixture("mock-estate.yaml"))
	noCert := client(t, s.grpc, credentials.NewTLS(&tls.Config{RootCAs: certs.Pool, MinVersion: tls.VersionTLS12}))
	if _, err := noCert.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc}); err == nil {
		t.Error("client without a certificate was accepted under mTLS")
	}
	pair, err := tls.LoadX509KeyPair(certs.ClientCert, certs.ClientKey)
	if err != nil {
		t.Fatal(err)
	}
	withCert := client(t, s.grpc, credentials.NewTLS(&tls.Config{RootCAs: certs.Pool, Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}))
	if _, err := withCert.Validate(ctx(t), &validatorv1.ValidateRequest{Document: doc}); err != nil {
		t.Errorf("client with a CA-signed certificate: %v", err)
	}
}

func TestACCVAL015(t *testing.T) {
	s := serveGRPC(t, nil, "--insecure-http")
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end) && !strings.Contains(s.stderr.String(), "without TLS"); {
		time.Sleep(20 * time.Millisecond) // the log line may trail the listener
	}
	if !strings.Contains(s.stderr.String(), "without TLS") {
		t.Errorf("plaintext gRPC did not log a warning: %s", s.stderr.String())
	}
	if err := s.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("SIGTERM: %v, want exit 0\n%s", err, s.stderr.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatal("server did not stop within 15 s of SIGTERM")
	}
	if c, err := net.Dial("tcp", s.grpc); err == nil {
		_ = c.Close()
		t.Error("gRPC port still open after shutdown")
	}
}
