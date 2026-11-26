package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: dedup [input [output]]")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("dedup: ")
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() > 2 {
		flag.Usage()
	}
	if err := run(flag.Args()); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	in, out := os.Stdin, os.Stdout
	var err error

	if len(args) > 0 && args[0] != "-" {
		in, err = os.Open(args[0])
		if err != nil {
			return err
		}
		defer in.Close()
	}
	if len(args) > 1 {
		out, err = os.Create(args[1])
		if err != nil {
			return err
		}
	}

	if err := dedup(in, out); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func dedup(r io.Reader, w io.Writer) error {
	seen := make(map[string]bool)
	s := bufio.NewScanner(r)

	for s.Scan() {
		line := s.Text()
		if !seen[line] {
			seen[line] = true
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
	}
	return s.Err()
}
