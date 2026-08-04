package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/asham5/jcanon/canon"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jcanon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "-", "output file, or - for stdout")
	check := fs.Bool("check", false, "exit 1 if input is not already canonical")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: jcanon [--out file] [--check] input.json")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	data, err := readInput(fs.Arg(0), stdin)
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	canonical, err := canon.Canonicalize(data)
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	if *check {
		if bytes.Equal(bytes.TrimSpace(data), canonical) {
			return 0
		}
		fmt.Fprintln(stderr, "jcanon: input is not canonical")
		return 1
	}
	if *outPath == "-" {
		if _, err := stdout.Write(append(canonical, '\n')); err != nil {
			fmt.Fprintf(stderr, "jcanon: %v\n", err)
			return 1
		}
		return 0
	}
	if err := os.WriteFile(*outPath, append(canonical, '\n'), 0o644); err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	return 0
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}
