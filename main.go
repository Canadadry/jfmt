package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Canadadry/jfmt/formatter"
)

func main() {
	width := flag.Int("w", 80, "max line width")
	flag.Parse()

	args := flag.Args()
	if len(args) > 1 {
		fmt.Fprintf(os.Stderr, "jfmt: too many arguments\n")
		os.Exit(1)
	}

	in := os.Stdin
	if len(args) == 1 {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "jfmt: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	if err := formatter.Format(in, os.Stdout, *width); err != nil {
		fmt.Fprintf(os.Stderr, "jfmt: %v\n", err)
		os.Exit(1)
	}
}
