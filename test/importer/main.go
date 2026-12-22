// Command importer is a stand-in for another application that imports the
// gleip validator as a library. It must build with only the public
// packages and the default vendor set; task test:importer builds and runs
// it on a Cisco and an FRR config.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	_ "github.com/gamethis/gleipnet/plugins/defaults"
	"github.com/gamethis/gleipnet/validate"
)

func main() {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	rep := validate.ValidateBytes(context.Background(), b)
	fmt.Printf("valid=%v errors=%d warnings=%d\n", rep.Valid, rep.Errors, rep.Warnings)
	if !rep.Valid {
		os.Exit(1)
	}
}
