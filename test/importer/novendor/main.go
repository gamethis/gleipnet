// Command novendor imports the validator with no vendor plugin. Every
// device must then fail with CV3007, never pass (ADR-0056 section 5). It
// exits 0 only when that holds; task test:importer runs it.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/gamethis/gleipnet/validate"
)

func main() {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	rep := validate.ValidateBytes(context.Background(), b)
	flagged := map[string]bool{}
	for _, is := range rep.Issues {
		if is.Code == validate.CodeNotInBuild {
			flagged[is.Device] = true
		}
	}
	fmt.Printf("valid=%v devices=%d not-in-build=%d\n", rep.Valid, len(rep.Devices), len(flagged))
	if rep.Valid || len(rep.Devices) == 0 || len(flagged) != len(rep.Devices) {
		fmt.Fprintln(os.Stderr, "every device must fail with CV3007 when no vendor is registered")
		os.Exit(1)
	}
}
