package main

import (
	"os"

	"github.com/iacstack/iac-policy-gate/internal/gate"
)

func main() {
	os.Exit(gate.Run(os.Args[1:], os.Stdout, os.Stderr))
}
