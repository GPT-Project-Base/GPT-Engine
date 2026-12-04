package main

import (
	"os"
	"io"
	"fmt"
)

func main() {
	err := run(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[engine] Error: %s\n", err)
	}
}

func run(args []string, stderr io.Writer) error {
	fmt.Print("Ran something")
	return nil
}
