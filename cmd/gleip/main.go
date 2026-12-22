// Command gleip is the configuration layer: validator, publisher, executor
// and poller, each as a one-shot command or a server.
//
// The vendors it carries are chosen at build time (ADR-0056): by default
// every vendor whose platform ADR is Accepted. Build tags pick others:
//
//	go build -tags gleip_full                  every in-tree vendor
//	go build -tags gleip_custom,gleip_cisco    only Cisco
//
// or task build VENDORS=cisco. A config for a vendor the build leaves out
// fails with CV3007.
package main

import "github.com/gamethis/gleipnet/gleip"

func main() { gleip.Main() }
