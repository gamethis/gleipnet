package validatorsvc

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/testutil"
)

func newSvc(t *testing.T, mut func(*config.Validator)) (*Service, *bytes.Buffer) {
	cfg := config.DefaultValidator()
	if mut != nil {
		mut(&cfg)
	}
	var logs bytes.Buffer
	return New(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil))), &logs
}

func TestTLSConfig(t *testing.T) {
	c := testutil.NewCerts(t)
	tc, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: c.CA})
	if err != nil || tc.ClientAuth != tls.RequireAndVerifyClientCert || tc.MinVersion != tls.VersionTLS12 {
		t.Fatalf("%v %+v", err, tc)
	}
	if _, err := TLSConfig(config.Server{TLSCert: "nope", TLSKey: "nope"}); err == nil {
		t.Fatal("missing cert")
	}
	if _, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: "nope"}); err == nil {
		t.Fatal("missing CA")
	}
	junk := filepath.Join(t.TempDir(), "junk.pem")
	_ = os.WriteFile(junk, []byte("not pem"), 0o600)
	if _, err := TLSConfig(config.Server{TLSCert: c.ServerCert, TLSKey: c.ServerKey, ClientCA: junk}); err == nil {
		t.Fatal("junk CA")
	}
}

func serve(t *testing.T, cfg config.Validator) (string, context.CancelFunc, chan error, *bytes.Buffer) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	s := New(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	return ln.Addr().String(), cancel, done, &logs
}

func TestServeMutualTLS(t *testing.T) {
	c := testutil.NewCerts(t)
	cfg := config.DefaultValidator()
	cfg.Server.TLSCert, cfg.Server.TLSKey, cfg.Server.ClientCA = c.ServerCert, c.ServerKey, c.CA
	addr, cancel, done, _ := serve(t, cfg)

	client, err := tls.LoadX509KeyPair(c.ClientCert, c.ClientKey)
	if err != nil {
		t.Fatal(err)
	}
	withCert := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: c.Pool, Certificates: []tls.Certificate{client}}}}
	resp, err := withCert.Get("https://" + addr + "/healthz")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("mTLS client: %v", err)
	}
	resp.Body.Close()

	noCert := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: c.Pool}}}
	if resp, err := noCert.Get("https://" + addr + "/healthz"); err == nil {
		resp.Body.Close()
		t.Fatal("client without certificate must be refused")
	}
	untrusting := &http.Client{Timeout: 5 * time.Second}
	if resp, err := untrusting.Get("https://" + addr + "/healthz"); err == nil {
		resp.Body.Close()
		t.Fatal("client must verify the server certificate by default")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestServeInsecureWarnsAndShutsDown(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.InsecureHTTP = true
	addr, cancel, done, logs := serve(t, cfg)
	resp, err := http.Get("http://" + addr + "/readyz")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v", err)
	}
	resp.Body.Close()
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	out := logs.String()
	if !strings.Contains(out, `"level":"WARN"`) || !strings.Contains(out, "insecure_http") || !strings.Contains(out, "validator stopped") {
		t.Fatal(out)
	}
}

func TestServeErrors(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.TLSCert = "missing"
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	s := New(cfg, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := s.Serve(context.Background(), ln); err == nil {
		t.Fatal("bad cert must fail")
	}
	ln.Close()
	cfg.Server.InsecureHTTP = true
	ln, _ = net.Listen("tcp", "127.0.0.1:0")
	ln.Close()
	if err := New(cfg, nil, slog.New(slog.NewTextHandler(io.Discard, nil))).Serve(context.Background(), ln); err == nil {
		t.Fatal("closed listener must fail")
	}
}

func TestShutdownTimeout(t *testing.T) {
	cfg := config.DefaultValidator()
	cfg.Server.InsecureHTTP = true
	cfg.Server.ShutdownTimeout = time.Nanosecond
	addr, cancel, done, _ := serve(t, cfg)
	// Hold a connection open mid-request so shutdown cannot finish in time.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("POST /v1/validate HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\nabc"))
	time.Sleep(100 * time.Millisecond)
	cancel()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "shutdown") {
		t.Fatalf("want shutdown timeout, got %v", err)
	}
}

// TestReadyzNotReady: /readyz answers 503 once the service stops being
// ready. The rest of the info endpoints are tested with real vendors in
// cmd/gleip/vendortests/validatorsvc.
func TestReadyzNotReady(t *testing.T) {
	s := New(config.DefaultValidator(), nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.ready.Store(false)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/readyz", nil))
	if rec.Code != 503 {
		t.Fatalf("/readyz when not ready: %d, want 503", rec.Code)
	}
}
