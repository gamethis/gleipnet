//go:build container

package container

// The in-process half of each parity case must hold the same vendors as the
// container image, which is built from cmd/gleip (ADR-0056).
import _ "github.com/gamethis/gleipnet/plugins/defaults"
