package main

import (
	"fmt"
	"os"

	"github.com/iacstack/iac-policy-gate/internal/gate"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
	os.Exit(gate.Run(os.Args[1:], os.Stdout, os.Stderr))
}
