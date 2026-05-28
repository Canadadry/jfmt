package main

import (
	"flag"
	"fmt"
	"os"

	"app/formatter"
)

func main() {
	width := flag.Int("w", 80, "max line width")
	flag.Parse()

	if err := formatter.Format(os.Stdin, os.Stdout, *width); err != nil {
		fmt.Fprintf(os.Stderr, "jfmt: %v\n", err)
		os.Exit(1)
	}
}
