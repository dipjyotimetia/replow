// Package main is a bootstrap executable. It deliberately exposes no product functionality.
package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, "Replow pre-implementation starter; no capture, replay or mock capabilities implemented.")
		fmt.Fprintln(stdout, "Usage: replow --help")
		return 0
	}
	// Avoid echoing unknown user arguments, which could accidentally contain secrets.
	fmt.Fprintln(stderr, "No supported product command. See replow --help.")
	return 64
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
