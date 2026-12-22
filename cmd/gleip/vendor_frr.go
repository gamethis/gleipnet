//go:build !gleip_custom || gleip_frr

package main

// FRR is in the default set (ADR-0046, ADR-0056).
import _ "github.com/gamethis/gleipnet/plugins/frr"
