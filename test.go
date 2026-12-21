package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	const size = 15 * 1024 * 1024
	const filename = "training-15mb.txt"

	content := bytes.Repeat([]byte("A"), size)
	if err := os.WriteFile(filename, content, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "create file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("created %s (%d bytes)\n", filename, size)
}
