// Package acceptance holds black-box acceptance tests (ADR-0016). They build
// the real gleip binary once and drive it only through its CLI, HTTP
// endpoints and files. The catalog of cases is catalog.yaml.
package acceptance

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gleip-acc-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if bin, err = buildGleip(dir, ""); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// buildGleip builds cmd/gleip into dir with the given build tags (empty for
// the default vendor set) and returns the binary's path.
func buildGleip(dir, tags string) (string, error) {
	path := filepath.Join(dir, "gleip"+strings.ReplaceAll(tags, ",", "-"))
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	build := exec.Command("go", "build", "-tags", tags, "-o", path, ".")
	build.Dir = filepath.Join(repoRoot(), "cmd", "gleip") // its own module (ADR-0056)
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build gleip -tags %q: %w\n%s", tags, err, out)
	}
	return path, nil
}

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func fixture(parts ...string) string {
	return filepath.Join(append([]string{repoRoot(), "testdata", "configs"}, parts...)...)
}

type result struct {
	code           int
	stdout, stderr string
}

// run executes the built binary with a clean GLEIP_* environment.
func run(t *testing.T, stdin io.Reader, args ...string) result {
	t.Helper()
	return runBin(t, bin, stdin, args...)
}

// runBin runs the binary at path, as run does for the default build.
func runBin(t *testing.T, path string, stdin io.Reader, args ...string) result {
	t.Helper()
	cmd := exec.Command(path, args...)
	cmd.Dir = repoRoot()
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GLEIP_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Stdin = stdin
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	return result{code, out.String(), errb.String()}
}

// serve starts "gleip validator serve" with extra args on a free port and
// returns its base URL. The process is stopped when the test ends.
func serve(t *testing.T, extra ...string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	args := append([]string{"validator", "serve", "--listen", addr}, extra...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = repoRoot()
	errb := &lockedBuffer{}
	cmd.Stderr = errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	base := "http://" + addr
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(base + "/healthz"); err == nil {
			resp.Body.Close()
			return base
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("server did not become healthy: %s", errb.String())
	return ""
}

// lockedBuffer is a bytes.Buffer safe to read while a child process's
// output goroutine is still writing to it.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
