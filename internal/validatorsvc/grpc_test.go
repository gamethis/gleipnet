package validatorsvc

import (
	"context"
	"crypto/tls"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
	"github.com/gamethis/gleipnet/internal/output"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

// startGRPC serves the gRPC API on a loopback port and returns a client.
func startGRPC(t *testing.T, mut func(*config.Validator), creds credentials.TransportCredentials) (validatorv1.ValidatorServiceClient, *Service, func() error) {
	t.Helper()
	s, _ := newSvc(t, mut)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- s.ServeGRPC(ctx, ln) }()
	conn, err := grpc.NewClient(ln.Addr().String(), grpc.WithTransportCredentials(creds))
	if err != nil {
		t.Fatal(err)
	}
	stop := func() error {
		_ = conn.Close()
		cancel()
		return <-errc
	}
	return validatorv1.NewValidatorServiceClient(conn), s, stop
}

func TestGRPCDefaultsFromConfig(t *testing.T) {
	c, _, stop := startGRPC(t, func(v *config.Validator) {
		v.Server.InsecureHTTP = true
		v.Region = "us-east4"
		v.Strict = true
	}, insecure.NewCredentials())
	defer func() { _ = stop() }()
	resp, err := c.Validate(context.Background(), &validatorv1.ValidateRequest{Document: testutil.Fixture(t, "configs", "mock-estate.yaml")})
	if err != nil || resp.GetReport().GetRegion() != "us-east4" || !resp.GetReport().GetStrict() {
		t.Fatalf("%v %v", resp, err)
	}
}

func TestGRPCMutualTLS(t *testing.T) {
	certs := testutil.NewCerts(t)
	clientCert, err := tls.LoadX509KeyPair(certs.ClientCert, certs.ClientKey)
	if err != nil {
		t.Fatal(err)
	}
	mut := func(v *config.Validator) {
		v.Server.TLSCert, v.Server.TLSKey, v.Server.ClientCA = certs.ServerCert, certs.ServerKey, certs.CA
	}
	good := credentials.NewTLS(&tls.Config{RootCAs: certs.Pool, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS12})
	c, _, stop := startGRPC(t, mut, good)
	if _, err := c.ListRules(context.Background(), &validatorv1.ListRulesRequest{}); err != nil {
		t.Fatalf("mTLS client refused: %v", err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}

	noCert := credentials.NewTLS(&tls.Config{RootCAs: certs.Pool, MinVersion: tls.VersionTLS12})
	c, _, stop = startGRPC(t, mut, noCert)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := c.ListRules(ctx, &validatorv1.ListRulesRequest{}); err == nil {
		t.Fatal("client without certificate was accepted")
	}
	_ = stop()
}

func TestGRPCServeErrors(t *testing.T) {
	s, _ := newSvc(t, func(v *config.Validator) { v.Server.TLSCert, v.Server.TLSKey = "/nope.crt", "/nope.key" })
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	if err := s.ServeGRPC(context.Background(), ln); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("bad cert: %v", err)
	}

	s, _ = newSvc(t, func(v *config.Validator) { v.Server.InsecureHTTP = true })
	closed, _ := net.Listen("tcp", "127.0.0.1:0")
	_ = closed.Close()
	if err := s.ServeGRPC(context.Background(), closed); err == nil {
		t.Fatal("closed listener: want error")
	}
}

func TestGRPCShutdownTimeout(t *testing.T) {
	s, _ := newSvc(t, func(v *config.Validator) { v.Server.InsecureHTTP = true; v.Server.ShutdownTimeout = time.Millisecond })
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- s.ServeGRPC(ctx, ln) }()
	// An open stream keeps GracefulStop waiting, so the timeout path runs.
	conn, err := grpc.NewClient(ln.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	stream, err := conn.NewStream(context.Background(), &grpc.StreamDesc{ClientStreams: true, ServerStreams: true}, "/gleipnet.validator.v1.ValidatorService/Validate")
	if err != nil {
		t.Fatal(err)
	}
	_ = stream
	time.Sleep(100 * time.Millisecond)
	cancel()
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
}

func TestReportRoundTrip(t *testing.T) {
	for _, f := range []string{"mock-estate.yaml", "device-all-options.yaml"} {
		rep := validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", f))
		back := ReportFromProto(ReportToProto(rep))
		var a, b strings.Builder
		if err := output.JSON(&a, rep); err != nil {
			t.Fatal(err)
		}
		if err := output.JSON(&b, back); err != nil {
			t.Fatal(err)
		}
		if a.String() != b.String() {
			t.Fatalf("%s: report changed through proto\n%s\n%s", f, a.String(), b.String())
		}
	}
}
