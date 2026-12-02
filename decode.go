package main

import (
	"flag"
	"fmt"
	"errors"
	"os"
	"strings"
)

func run(args []string) int {

	fs := flag.NewFlagSet("art-decoder", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage:
go run . [flags] "<encoded-string>"

Flags:
-h, --help	Show this help message
-stdin		Read input from standard input instead of an argument
-encoded	Encode plain airt into RLE groups instead of decoding
-opt		Only wrap runs in encode mode when shorter than raw tex`)

		}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp){
			return 1
		}
		return 1
	}

	if len(args) != 1 {
		fs.Usage()
		return 1
	}

	fmt.Println(args)


	idxOpenBr := strings.Index(args[0], "[")
	idxCloseBr := strings.Index(args[0], "]")
	if idxCloseBr < idxOpenBr {

	}

	return 0

}
