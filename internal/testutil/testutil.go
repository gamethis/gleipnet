// Package testutil holds helpers shared by gleip tests.
package testutil

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"flag"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/gamethis/gleipnet/validate"
)

// Update rewrites golden files instead of comparing against them
// (go test -update, run from the package's own module; the tasks
// fixtures:update, docs:update, docs:acceptance and issues:index pass it).
var Update = flag.Bool("update", false, "rewrite golden files")

// RepoRoot returns the repository root (the directory holding go.mod).
func RepoRoot(t testing.TB) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// Fixture reads a file under testdata/.
func Fixture(t testing.TB, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{RepoRoot(t), "testdata"}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// versionPlaceholder stands for validate.Version in goldens and docs output.
// Committed files carry no version string, so a release that changes
// validate.Version leaves them true (ADR-0057).
const versionPlaceholder = "vX.Y.Z"

// Unversion replaces every validate.Version in b with versionPlaceholder.
func Unversion(b []byte) []byte {
	if validate.Version == "" {
		return b
	}
	return bytes.ReplaceAll(b, []byte(validate.Version), []byte(versionPlaceholder))
}

// Golden compares got with testdata/golden/name, or rewrites it with -update.
// Both see got with the version replaced by versionPlaceholder.
func Golden(t testing.TB, name string, got []byte) {
	t.Helper()
	got = Unversion(got)
	path := filepath.Join(RepoRoot(t), "testdata", "golden", name)
	if *Update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden %s missing (run go test -update): %v", name, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("golden %s differs (run go test -update to accept):\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

// Certs is a throwaway CA plus server and client certificates, written as
// PEM files in a temp directory.
type Certs struct {
	CA, ServerCert, ServerKey, ClientCert, ClientKey string
	Pool                                             *x509.CertPool
}

// NewCerts creates certificates valid for 127.0.0.1 and localhost.
func NewCerts(t testing.TB) Certs {
	t.Helper()
	dir := t.TempDir()
	caKey := key(t)
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test-ca"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	c := Certs{CA: write(t, dir, "ca.pem", "CERTIFICATE", caDER), Pool: x509.NewCertPool()}
	c.Pool.AddCert(caCert)
	leaf := func(name string, serial int64, usage x509.ExtKeyUsage) (string, string) {
		k := key(t)
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage},
			IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, DNSNames: []string{"localhost"},
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &k.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		kb, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			t.Fatal(err)
		}
		return write(t, dir, name+".pem", "CERTIFICATE", der), write(t, dir, name+"-key.pem", "EC PRIVATE KEY", kb)
	}
	c.ServerCert, c.ServerKey = leaf("server", 2, x509.ExtKeyUsageServerAuth)
	c.ClientCert, c.ClientKey = leaf("client", 3, x509.ExtKeyUsageClientAuth)
	return c
}

func key(t testing.TB) *ecdsa.PrivateKey {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func write(t testing.TB, dir, name, typ string, der []byte) string {
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// FailWriter fails every write after the first n bytes.
type FailWriter struct{ N int }

// Write implements io.Writer.
func (f *FailWriter) Write(p []byte) (int, error) {
	if f.N <= 0 {
		return 0, errors.New("write failed")
	}
	if len(p) > f.N {
		n := f.N
		f.N = 0
		return n, errors.New("write failed")
	}
	f.N -= len(p)
	return len(p), nil
}
