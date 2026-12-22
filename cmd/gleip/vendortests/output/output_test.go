package outputtest

import (
	"bytes"
	"context"
	"github.com/gamethis/gleipnet/internal/output"
	"testing"

	"github.com/gamethis/gleipnet/internal/testutil"
	"github.com/gamethis/gleipnet/validate"
)

func reports(t *testing.T) map[string]*validate.Report {
	return map[string]*validate.Report{
		"mock-estate": validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", "mock-estate.yaml"), validate.WithRegion("us-west1")),
		"syntax":      validate.ValidateBytes(context.Background(), []byte("apiVersion: gleipnet/v1\nkind: [\n")),
		"invalid":     validate.ValidateBytes(context.Background(), testutil.Fixture(t, "configs", "invalid", "nxapi-on-iosxe.yaml")),
	}
}

func TestGolden(t *testing.T) {
	for name, rep := range reports(t) {
		for _, f := range output.Formats {
			t.Run(name+"."+f, func(t *testing.T) {
				var buf bytes.Buffer
				if err := output.Render(&buf, rep, f); err != nil {
					t.Fatal(err)
				}
				testutil.Golden(t, "output/"+name+"."+f, buf.Bytes())
			})
		}
	}
}
