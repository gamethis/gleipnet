//go:build container

// Package container holds the container acceptance level (ADR-0055): the
// gleip servers run in Docker containers on a per-run network, driven only
// through the docker command line.
package container

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"testing"
)

const (
	labelKey      = "gleipnet.acceptance.run"
	containerPort = "8443"
)

// env is the topology shared by every test in one run.
var env struct {
	runID     string
	prefix    string // gleip-acc-<run id>
	validator string // container name
	baseURL   string // https://127.0.0.1:<published port>
	client    *http.Client
	plainURL  string // http:// on the same port
	secrets   [][]byte
}

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// docker runs the docker command line and returns its combined output.
func docker(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err != nil {
		return out.String(), fmt.Errorf("docker %s: %w\n%s", strings.Join(args, " "), err, out.String())
	}
	return out.String(), nil
}

const setupHelp = `container tests need a running Docker engine: "docker info" must show "Server Version".
  Linux: install Docker Engine and start it.
  WSL Debian: turn on Docker Desktop's WSL integration for this distro, or run an engine in it.
  To skip on purpose, set GLEIP_CONTAINER=skip.`

// probe reports whether a Docker engine is running. It reads the output of
// docker info, not its exit code: the Docker Desktop stub in WSL exits 0.
func probe(ctx context.Context) (bool, string) {
	out, _ := exec.CommandContext(ctx, "docker", "info").CombinedOutput()
	return engineRunning(string(out)), string(out)
}

func engineRunning(dockerInfo string) bool {
	return strings.Contains(dockerInfo, "Server Version:")
}

// needEngine skips a test that needs the run's containers. It only skips in
// GLEIP_CONTAINER=skip mode, where TestMain starts none; the pure tests in
// this package still run there.
func needEngine(t *testing.T) {
	t.Helper()
	if env.validator == "" {
		t.Skip("no Docker engine and GLEIP_CONTAINER=skip")
	}
}

const (
	// setupTimeout bounds build, network and container start, so a hung
	// docker command ends the run through cleanup, not through go test's
	// own timeout panic, which skips cleanup.
	setupTimeout = 10 * time.Minute
	// staleAfter is how old a run's objects must be before a later run
	// removes them. Longer than the 20 minute go test timeout, so a run
	// that is still going is never swept.
	staleAfter = time.Hour
)

// newRunID returns a run id that carries its start time: 8 hex digits of
// Unix seconds, then 4 random hex digits.
func newRunID(now time.Time) string {
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%08x%s", uint32(now.Unix()), hex.EncodeToString(b))
}

// runStarted reads the start time out of a run id; ok is false for anything
// that is not a run id from newRunID.
func runStarted(id string) (time.Time, bool) {
	if len(id) != 12 {
		return time.Time{}, false
	}
	n, err := strconv.ParseUint(id[:8], 16, 32)
	if err != nil {
		return time.Time{}, false
	}
	if _, err := hex.DecodeString(id[8:]); err != nil {
		return time.Time{}, false
	}
	return time.Unix(int64(n), 0), true
}

// staleRuns takes "<object id> <run id>" lines and returns the object ids
// whose run started more than staleAfter before now. A line it cannot read
// is left alone, so the sweep never removes what it does not understand.
func staleRuns(listing string, now time.Time) []string {
	var ids []string
	for _, line := range strings.Split(listing, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		if started, ok := runStarted(f[1]); ok && now.Sub(started) > staleAfter {
			ids = append(ids, f[0])
		}
	}
	return ids
}

// runIDFromImage reads the run id out of "gleip-acc-<run id>-gleip".
func runIDFromImage(repo string) string {
	rest, ok := strings.CutPrefix(repo, "gleip-acc-")
	if !ok {
		return ""
	}
	id, _, _ := strings.Cut(rest, "-")
	return id
}

// sweepStale removes what an earlier run left behind because it was killed
// (SIGKILL, a go test timeout panic, a lost runner): objects with the label
// key whose run id is more than staleAfter old. It never touches another
// run that is still young, and it is best effort: errors are ignored.
func sweepStale(ctx context.Context, now time.Time) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	byLabel := `{{.ID}} {{.Label "` + labelKey + `"}}`
	if out, err := docker(ctx, "ps", "-a", "--filter", "label="+labelKey, "--format", byLabel); err == nil {
		if ids := staleRuns(out, now); len(ids) > 0 {
			_, _ = docker(ctx, append([]string{"rm", "-f"}, ids...)...)
		}
	}
	if out, err := docker(ctx, "network", "ls", "--filter", "label="+labelKey, "--format", byLabel); err == nil {
		if ids := staleRuns(out, now); len(ids) > 0 {
			_, _ = docker(ctx, append([]string{"network", "rm"}, ids...)...)
		}
	}
	// docker image ls cannot print a label; the run id is in the tag.
	if out, err := docker(ctx, "image", "ls", "--filter", "label="+labelKey, "--format", "{{.ID}} {{.Repository}}"); err == nil {
		var lines []string
		for _, line := range strings.Split(out, "\n") {
			if f := strings.Fields(line); len(f) == 2 {
				lines = append(lines, f[0]+" "+runIDFromImage(f[1]))
			}
		}
		if ids := staleRuns(strings.Join(lines, "\n"), now); len(ids) > 0 {
			_, _ = docker(ctx, append([]string{"image", "rm", "-f"}, ids...)...)
		}
	}
}

func TestMain(m *testing.M) {
	ctx := context.Background()
	if ok, out := probe(ctx); !ok {
		if os.Getenv("GLEIP_CONTAINER") == "skip" {
			// Only the tests that need no engine run. The run still fails:
			// the container level never passes without running (ADR-0055
			// Amendment 1), so a skip can never turn a job green.
			code := m.Run()
			fmt.Fprintln(os.Stderr, "container cases NOT RUN: GLEIP_CONTAINER=skip and no Docker engine; failing on purpose")
			if code == 0 {
				code = 1
			}
			os.Exit(code)
		}
		fmt.Fprintf(os.Stderr, "container tests NOT RUN: no Docker engine.\n%s\ndocker info said:\n%s\n", setupHelp, out)
		os.Exit(1)
	}
	sweepStale(ctx, time.Now())
	env.runID = newRunID(time.Now())
	env.prefix = "gleip-acc-" + env.runID
	tmp, err := os.MkdirTemp("", env.prefix+"-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// Ctrl-C and SIGTERM clean up too. SIGKILL and a go test timeout panic
	// cannot be caught; the next run's sweepStale removes what they leave.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigs
		cleanup(context.Background())
		_ = os.RemoveAll(tmp)
		os.Exit(130)
	}()
	code := 2
	sctx, cancel := context.WithTimeout(ctx, setupTimeout)
	if err := setup(sctx, tmp); err != nil {
		fmt.Fprintf(os.Stderr, "container setup: %v\n", err)
	} else {
		code = m.Run()
	}
	cancel()
	cleanup(ctx)
	_ = os.RemoveAll(tmp)
	os.Exit(code)
}

// cleanup removes only objects that carry this run's label.
func cleanup(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	f := "label=" + labelKey + "=" + env.runID
	if ids, _ := docker(ctx, "ps", "-aq", "--filter", f); strings.TrimSpace(ids) != "" {
		_, _ = docker(ctx, append([]string{"rm", "-f"}, strings.Fields(ids)...)...)
	}
	if ids, _ := docker(ctx, "network", "ls", "-q", "--filter", f); strings.TrimSpace(ids) != "" {
		_, _ = docker(ctx, append([]string{"network", "rm"}, strings.Fields(ids)...)...)
	}
	if ids, _ := docker(ctx, "image", "ls", "-q", "--filter", f); strings.TrimSpace(ids) != "" {
		_, _ = docker(ctx, append([]string{"image", "rm", "-f"}, strings.Fields(ids)...)...)
	}
}

func setup(ctx context.Context, tmp string) error {
	label := labelKey + "=" + env.runID

	// Static binary and image.
	bctx := filepath.Join(tmp, "image")
	if err := os.MkdirAll(bctx, 0o755); err != nil {
		return err
	}
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", filepath.Join(bctx, "gleip"), ".")
	build.Dir = filepath.Join(repoRoot(), "cmd", "gleip") // its own module (ADR-0056)
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux")
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build gleip: %w\n%s", err, out)
	}
	df, err := os.ReadFile(filepath.Join(repoRoot(), "test", "container", "Dockerfile"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(bctx, "Dockerfile"), df, 0o644); err != nil {
		return err
	}
	image := env.prefix + "-gleip:test"
	if _, err := docker(ctx, "build", "--label", label, "-t", image, bctx); err != nil {
		return err
	}

	// Per-run CA and server certificate.
	certDir := filepath.Join(tmp, "certs")
	if err := writeCerts(certDir); err != nil {
		return err
	}

	// Management network and validator container.
	mgmt := env.prefix + "-mgmt"
	if _, err := docker(ctx, "network", "create", "--label", label, mgmt); err != nil {
		return err
	}
	env.validator = env.prefix + "-validator"
	args := []string{"run", "-d", "--name", env.validator, "--label", label,
		"--network", mgmt, "-p", "127.0.0.1::" + containerPort,
		"-v", certDir + ":/certs:ro"}
	if uid, gid := os.Getuid(), os.Getgid(); uid >= 0 {
		// The key file is 0600 and owned by the test user.
		args = append(args, "--user", fmt.Sprintf("%d:%d", uid, gid))
	}
	args = append(args, image, "validator", "serve", "--listen", ":"+containerPort,
		"--tls-cert", "/certs/server.pem", "--tls-key", "/certs/server-key.pem")
	if _, err := docker(ctx, args...); err != nil {
		return err
	}
	out, err := docker(ctx, "port", env.validator, containerPort+"/tcp")
	if err != nil {
		// No published port usually means the container already exited.
		logs, _ := docker(ctx, "logs", env.validator)
		return fmt.Errorf("%w\nvalidator logs:\n%s", err, logs)
	}
	hostPort := ""
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasPrefix(line, "127.0.0.1:") {
			hostPort = strings.TrimSpace(line)
		}
	}
	if hostPort == "" {
		return fmt.Errorf("no 127.0.0.1 port published for %s: %q", env.validator, out)
	}
	env.baseURL = "https://" + hostPort
	env.plainURL = "http://" + hostPort
	return waitReady(ctx)
}

func waitReady(ctx context.Context) error {
	deadline := time.Now().Add(60 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		// A container that has exited will never become ready: say why now.
		if state, err := docker(ctx, "inspect", "-f", "{{.State.Running}}", env.validator); err == nil && strings.TrimSpace(state) != "true" {
			logs, _ := docker(ctx, "logs", env.validator)
			return fmt.Errorf("validator container exited before it was ready\nlogs:\n%s", logs)
		}
		last = readyOnce(ctx)
		if last == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	logs, _ := docker(ctx, "logs", env.validator)
	return fmt.Errorf("validator not ready after 60s: %w\nlogs:\n%s", last, logs)
}

// readyOnce makes one /readyz request, bounded to 5 seconds so a hung
// connection cannot eat the whole readiness window.
func readyOnce(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, env.baseURL+"/readyz", nil)
	if err != nil {
		return err
	}
	resp, err := env.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("readyz: %d", resp.StatusCode)
	}
	return nil
}

// writeCerts makes a CA for this run and a server certificate for
// 127.0.0.1 and localhost, and builds the verifying client.
func writeCerts(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	now := time.Now()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: env.prefix + "-ca"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(6 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		return err
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		return err
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "validator"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(6 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, DNSNames: []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &k.PublicKey, caKey)
	if err != nil {
		return err
	}
	kb, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return err
	}
	cab, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		return err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	files := map[string][]byte{
		"ca.pem":         pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}),
		"server.pem":     pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		"server-key.pem": keyPEM,
	}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			return err
		}
	}
	// Registered secrets for the log scan: both private keys, as PEM and
	// as their base64 body, which is what a leak would most likely show.
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: cab})
	for _, p := range [][]byte{keyPEM, caPEM} {
		env.secrets = append(env.secrets, pemBody(p))
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	env.client = &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}},
	}
	return nil
}

// pemBody returns the first base64 line of a PEM block, long enough to be
// unique and short enough to match even if a log wraps lines.
func pemBody(p []byte) []byte {
	lines := bytes.Split(p, []byte("\n"))
	if len(lines) > 1 {
		return lines[1]
	}
	return p
}

var errNoExpect = errors.New("first line must be '# expect: CODE @ path'")
