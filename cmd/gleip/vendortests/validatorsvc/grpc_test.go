package validatorsvctest

import (
	"context"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/gamethis/gleipnet/internal/config"
	"github.com/gamethis/gleipnet/internal/gen/validatorv1"
	"github.com/gamethis/gleipnet/internal/output"
	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/internal/validatorsvc"
	"github.com/gamethis/gleipnet/validate"
)

// startGRPC serves the gRPC API on a loopback port and returns a client.
func startGRPC(t *testing.T, mut func(*config.Validator), creds credentials.TransportCredentials) (validatorv1.ValidatorServiceClient, *validatorsvc.Service, func() error) {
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

func TestGRPCValidateAndRules(t *testing.T) {
	c, s, stop := startGRPC(t, func(v *config.Validator) { v.Server.InsecureHTTP = true; v.Server.MaxBodyBytes = 64 << 10 }, insecure.NewCredentials())
	ctx := context.Background()
	estate := testutil.Fixture(t, "configs", "mock-estate.yaml")

	resp, err := c.Validate(ctx, &validatorv1.ValidateRequest{Document: estate})
	if err != nil || !resp.GetReport().GetValid() || resp.GetReport().GetWarnings() != 1 {
		t.Fatalf("validate: %v %v", resp, err)
	}
	resp, err = c.Validate(ctx, &validatorv1.ValidateRequest{Document: estate, Region: "us-central1", Strict: true})
	if err != nil || resp.GetReport().GetRegion() != "us-central1" || !resp.GetReport().GetStrict() {
		t.Fatalf("region+strict: %v %v", resp, err)
	}
	bad := testutil.Fixture(t, "configs", "invalid", "vlan-4095.yaml")
	resp, err = c.Validate(ctx, &validatorv1.ValidateRequest{Document: bad})
	if err != nil || resp.GetReport().GetValid() || len(resp.GetReport().GetIssues()) == 0 {
		t.Fatalf("invalid doc must be a normal response: %v %v", resp, err)
	}
	if _, err = c.Validate(ctx, &validatorv1.ValidateRequest{Document: make([]byte, 65<<10)}); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("too large: %v", err)
	}
	rules, err := c.ListRules(ctx, &validatorv1.ListRulesRequest{})
	if err != nil || len(rules.GetRules()) != len(validate.Rules()) || rules.GetRules()[0].GetCode() == "" {
		t.Fatalf("rules: %v %v", rules, err)
	}
	// The counters, as /metrics shows them.
	metrics := do(t, s.Handler(), "GET", "/metrics", nil).Body.String()
	for _, want := range []string{"gleipnet_validator_requests_total 4\n", "gleipnet_validator_results_total{valid=\"true\"} 2\n",
		"gleipnet_validator_results_total{valid=\"false\"} 1\n", "gleipnet_validator_rejected_total{reason=\"too_large\"} 1\n"} {
		if !strings.Contains(metrics, want) {
			t.Fatalf("metrics lack %q:\n%s", want, metrics)
		}
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
}

// TestReportRoundTrip: a report survives the proto form unchanged. It needs
// real vendors: with none registered the reports carry no model profile, so
// a field dropped from the proto mapping would pass unseen.
func TestReportRoundTrip(t *testing.T) {
	for _, f := range []string{"mock-estate.yaml", "device-all-options.yaml"} {
		rep := validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", f))
		back := validatorsvc.ReportFromProto(validatorsvc.ReportToProto(rep))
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
