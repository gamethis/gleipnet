//go:build container

package container

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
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
	"github.com/gamethis/gleipnet/internal/validatorsvc"
)

// validConfigs lists every config ADR-0055 section 2 gives a topology.
func validConfigs(t *testing.T) []string {
	t.Helper()
	root := repoRoot()
	var files []string
	for _, pat := range []string{
		filepath.Join(root, "testdata", "configs", "*.yaml"),
		filepath.Join(root, "test", "acceptance", "testdata", "all-fields", "*.yaml"),
		filepath.Join(root, "demo", "*.yaml"),
	} {
		m, err := filepath.Glob(pat)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Fatal("no configs found")
	}
	return files
}

func rel(t *testing.T, f string) string {
	r, err := filepath.Rel(repoRoot(), f)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(r)
}

// post sends a config to the validator container over verified TLS.
func post(t *testing.T, body []byte) (int, []byte) {
	t.Helper()
	resp, err := env.client.Post(env.baseURL+"/v1/validate", "application/yaml", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

// inProcess runs the same validator service in this process, with the same
// defaults as the container (no model catalog, no region, not strict).
func inProcess(t *testing.T, body []byte) (int, []byte) {
	t.Helper()
	svc := validatorsvc.New(config.DefaultValidator(), nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/validate", bytes.NewReader(body))
	svc.Handler().ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// checkReport fails a response that is not a validation report: the same
// error on both sides of a parity check (413, 400, an HTML page) must not
// count as parity.
func checkReport(status int, body []byte) error {
	if status != http.StatusOK && status != http.StatusUnprocessableEntity {
		return fmt.Errorf("status %d, want 200 or 422", status)
	}
	var rep struct {
		Valid *bool `json:"valid"`
	}
	if err := json.Unmarshal(body, &rep); err != nil {
		return fmt.Errorf("body is not JSON: %w", err)
	}
	if rep.Valid == nil {
		return errors.New("body has no valid field")
	}
	if *rep.Valid != (status == http.StatusOK) {
		return fmt.Errorf("status %d disagrees with valid=%v", status, *rep.Valid)
	}
	return nil
}

func TestACCCTR001(t *testing.T) {
	needEngine(t)
	var ok, rejected int
	for _, f := range validConfigs(t) {
		t.Run(rel(t, f), func(t *testing.T) {
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			gotCode, got := post(t, body)
			wantCode, want := inProcess(t, body)
			if gotCode != wantCode || !bytes.Equal(got, want) {
				t.Fatalf("container %d, in-process %d\n--- container\n%s\n--- in-process\n%s", gotCode, wantCode, got, want)
			}
			if err := checkReport(gotCode, got); err != nil {
				t.Fatal(err)
			}
			if gotCode == http.StatusOK {
				ok++
			} else {
				rejected++
			}
		})
	}
	// Parity of two refusals proves nothing: both outcomes must occur.
	if ok == 0 || rejected == 0 {
		t.Fatalf("%d configs valid and %d invalid; parity needs both", ok, rejected)
	}
}

// expectHeader reads "# expect: CODE @ path" from a fixture's first line.
func expectHeader(f string) (code, path string, err error) {
	fh, err := os.Open(f)
	if err != nil {
		return "", "", err
	}
	defer fh.Close()
	line, _ := bufio.NewReader(fh).ReadString('\n')
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "# expect:")
	if !ok {
		return "", "", errNoExpect
	}
	code, path, _ = strings.Cut(rest, "@")
	return strings.TrimSpace(code), strings.TrimSpace(path), nil
}

// invalidFixtures lists testdata/configs/invalid/*.yaml.
func invalidFixtures(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoRoot(), "testdata", "configs", "invalid", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no invalid fixtures: %v", err)
	}
	return files
}

// hasIssue checks a JSON report for status 422, valid false and an issue
// with the given code and, when path is not empty, that path.
func hasIssue(status int, body []byte, code, path string) error {
	var rep struct {
		Valid  bool `json:"valid"`
		Issues []struct {
			Code string `json:"code"`
			Path string `json:"path"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(body, &rep); err != nil {
		return fmt.Errorf("report is not JSON (%d): %w\n%s", status, err, body)
	}
	if status != http.StatusUnprocessableEntity || rep.Valid {
		return fmt.Errorf("status %d valid %v, want 422 false", status, rep.Valid)
	}
	for _, i := range rep.Issues {
		if i.Code == code && (path == "" || i.Path == path) {
			return nil
		}
	}
	return fmt.Errorf("no %s @ %s in %s", code, path, body)
}

func TestACCCTR002(t *testing.T) {
	needEngine(t)
	for _, f := range invalidFixtures(t) {
		t.Run(rel(t, f), func(t *testing.T) {
			code, path, err := expectHeader(f)
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			body, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			status, b := post(t, body)
			if err := hasIssue(status, b, code, path); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestACCCTR003(t *testing.T) {
	needEngine(t)
	// Positive control: the TLS service is up. Without it a dead container
	// would look like "plain HTTP refused".
	resp, err := env.client.Get(env.baseURL + "/healthz")
	if err != nil {
		t.Fatalf("TLS service not reachable: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("TLS /healthz got %d, want 200", resp.StatusCode)
	}

	resp, err = (&http.Client{Timeout: env.client.Timeout}).Get(env.plainURL + "/healthz")
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			t.Fatalf("plain HTTP timed out, not refused: %v", err)
		}
		return // refused or reset: no plain HTTP service
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("plain HTTP to the TLS port got 200")
	}
	// Go's TLS server answers a plain request with 400 and closes.
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("plain HTTP got %d, want a refusal or 400", resp.StatusCode)
	}
}

// probeConfig is the plaintext-password fixture with secret as the password.
func probeConfig(t *testing.T, secret string) []byte {
	t.Helper()
	fixture, err := os.ReadFile(filepath.Join(repoRoot(), "testdata", "configs", "invalid", "plaintext-password.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(fixture, []byte(fixturePassword)) {
		t.Fatalf("fixture no longer holds %q; the probe would send no secret", fixturePassword)
	}
	return bytes.ReplaceAll(fixture, []byte(fixturePassword), []byte(secret))
}

// fixturePassword is the literal in testdata/configs/invalid/plaintext-password.yaml.
const fixturePassword = "Sup3rSecret"

// leaked returns the index of every secret that appears in text.
func leaked(text string, secrets [][]byte) []int {
	var hits []int
	for i, s := range secrets {
		if len(s) > 0 && strings.Contains(text, string(s)) {
			hits = append(hits, i)
		}
	}
	return hits
}

// TestACCCTR004 runs last in this file, after the other cases have made the
// server log. It sends the validator a run-unique plaintext secret in a
// config it must reject, then scans the response and docker logs for that
// secret and the run's private keys, and only then writes the logs to
// GLEIP_CONTAINER_OUT for upload (ADR-0055 Amendment 1, Evidence).
func TestACCCTR004(t *testing.T) {
	needEngine(t)
	rnd := make([]byte, 8)
	_, _ = rand.Read(rnd)
	secret := "pw-" + env.runID + "-" + hex.EncodeToString(rnd)
	status, resp := post(t, probeConfig(t, secret))
	if status != http.StatusUnprocessableEntity || !bytes.Contains(resp, []byte("CV2004")) {
		t.Fatalf("probe config got %d, want 422 with CV2004 (plaintext secret)", status)
	}
	secrets := append(append([][]byte{}, env.secrets...), []byte(secret))
	if hits := leaked(string(resp), secrets[len(secrets)-1:]); len(hits) > 0 {
		t.Fatal("validator response echoes the plaintext secret")
	}

	logs, err := docker(context.Background(), "logs", env.validator)
	if err != nil {
		t.Fatal(err)
	}
	if logs == "" {
		t.Fatal("validator wrote no logs; the scan would prove nothing")
	}
	for i, s := range secrets {
		if len(s) == 0 {
			t.Fatalf("registered secret %d is empty", i)
		}
	}
	if hits := leaked(logs, secrets); len(hits) > 0 {
		t.Fatalf("registered secret %v found in container logs; logs not written", hits)
	}
	if strings.Contains(logs, "PRIVATE KEY") {
		t.Fatal("container logs hold a PEM private key; logs not written")
	}
	if out := os.Getenv("GLEIP_CONTAINER_OUT"); out != "" {
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, env.validator+".log"), []byte(logs), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEngineProbe(t *testing.T) {
	stub := "The command 'docker' could not be found in this WSL 2 distro.\n"
	if engineRunning(stub) {
		t.Fatal("WSL stub output taken for a running engine")
	}
	if !engineRunning("Client:\n Version: 27.0\nServer:\n Server Version: 27.0.3\n") {
		t.Fatal("real docker info not recognised")
	}
}

// The tests below need no Docker engine. They run with GLEIP_CONTAINER=skip,
// and they show that the container cases can fail: each one drives the same
// check the container case uses against the in-process service or against
// input made to fail.

func TestInProcessBaseline(t *testing.T) {
	var ok, rejected int
	for _, f := range validConfigs(t) {
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		status, b := inProcess(t, body)
		if err := checkReport(status, b); err != nil {
			t.Fatalf("%s: %v", rel(t, f), err)
		}
		if status == http.StatusOK {
			ok++
		} else {
			rejected++
		}
	}
	if ok == 0 || rejected == 0 {
		t.Fatalf("%d configs valid and %d invalid; ACC-CTR-001 needs both", ok, rejected)
	}
}

func TestCheckReportRejectsNonReports(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{
		"too large":      {http.StatusRequestEntityTooLarge, `{"error":"too big"}`},
		"bad request":    {http.StatusBadRequest, `{"error":"x"}`},
		"html":           {http.StatusOK, `<html></html>`},
		"no valid field": {http.StatusOK, `{"issues":[]}`},
		"status flipped": {http.StatusOK, `{"valid":false}`},
	} {
		if checkReport(c.status, []byte(c.body)) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := checkReport(http.StatusOK, []byte(`{"valid":true}`)); err != nil {
		t.Errorf("good report refused: %v", err)
	}
}

func TestInvalidFixturesInProcess(t *testing.T) {
	for _, f := range invalidFixtures(t) {
		code, path, err := expectHeader(f)
		if err != nil {
			t.Fatalf("%s: %v", rel(t, f), err)
		}
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		status, b := inProcess(t, body)
		if err := hasIssue(status, b, code, path); err != nil {
			t.Errorf("%s: %v", rel(t, f), err)
		}
		if hasIssue(status, b, "CV0000", path) == nil {
			t.Errorf("%s: an unexpected code was accepted", rel(t, f))
		}
	}
}

func TestProbeSecretNotEchoed(t *testing.T) {
	const secret = "pw-test-0123456789abcdef"
	status, b := inProcess(t, probeConfig(t, secret))
	if err := hasIssue(status, b, "CV2004", ""); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte(secret)) {
		t.Fatalf("report echoes the secret: %s", b)
	}
}

func TestSecretScanDetects(t *testing.T) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
	secrets := [][]byte{pemBody(keyPEM), []byte("pw-run-secret")}
	oneLine := base64.StdEncoding.EncodeToString(der)
	for name, log := range map[string]string{
		"pem":             string(keyPEM),
		"base64 one line": `{"msg":"key","v":"` + oneLine + `"}`,
		"password":        `{"msg":"got pw-run-secret"}`,
	} {
		if len(leaked(log, secrets)) == 0 {
			t.Errorf("%s: leak not found", name)
		}
	}
	if hits := leaked(`{"msg":"request","path":"/v1/validate"}`, secrets); len(hits) != 0 {
		t.Errorf("clean log flagged: %v", hits)
	}
	if hits := leaked("anything", [][]byte{nil}); len(hits) != 0 {
		t.Errorf("empty secret matches everything: %v", hits)
	}
}

func TestRunIDCarriesStartTime(t *testing.T) {
	at := time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC)
	id := newRunID(at)
	got, ok := runStarted(id)
	if !ok || !got.Equal(at) {
		t.Fatalf("run id %q reads back as %v %v, want %v", id, got, ok, at)
	}
	if newRunID(at) == id {
		t.Fatal("two run ids at the same second are equal")
	}
	for _, bad := range []string{"", "abc", "zzzzzzzzzzzz", "0123456789abcd", "gleip-acc-x"} {
		if _, ok := runStarted(bad); ok {
			t.Errorf("%q read as a run id", bad)
		}
	}
}

func TestStaleRuns(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	old := newRunID(now.Add(-2 * time.Hour))
	young := newRunID(now.Add(-10 * time.Minute))
	edge := newRunID(now.Add(-staleAfter))
	listing := strings.Join([]string{
		"aaa " + old,
		"bbb " + young,
		"ccc " + edge,   // exactly staleAfter old: kept
		"ddd not-a-run", // unreadable: kept
		"eee",           // no run id: kept
		"fff " + old + " extra",
		"",
	}, "\n")
	got := staleRuns(listing, now)
	if len(got) != 1 || got[0] != "aaa" {
		t.Fatalf("stale = %v, want [aaa]", got)
	}
	if id := runIDFromImage("gleip-acc-" + old + "-gleip"); id != old {
		t.Fatalf("image run id %q, want %q", id, old)
	}
	if id := runIDFromImage("alpine"); id != "" {
		t.Fatalf("foreign image read as run %q", id)
	}
}
