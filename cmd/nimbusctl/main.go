// Command nimbusctl is the single Nimbus-Systems binary (decision D-01).
// Every role (control, agent, edge, store, witness) will become a subcommand.
// In Phase 0 it only reports its version, so CI has something real to build.
package main

import (
	"fmt"
	"os"
)

// version is overridden at build time:
//
//	go build -ldflags "-X main.version=v0.1.0"
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("nimbusctl", version)
		return
	}
	fmt.Fprintln(os.Stderr, "nimbusctl: roles are not implemented yet (Phase 0). Try: nimbusctl version")
	os.Exit(2)
}
