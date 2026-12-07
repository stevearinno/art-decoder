package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string) int {
	input := ""
	var useStdin bool
	var encoded bool
	var opt bool
	var blink bool

	fs := flag.NewFlagSet("art-decoder", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	fs.BoolVar(&useStdin, "stdin", false, "Read input from standard input")
	fs.BoolVar(&encoded, "encoded", false, "Encode plain art")
	fs.BoolVar(&opt, "opt", false, "Optimize the encoding")
	fs.BoolVar(&blink, "blink", false, "Blinking output")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage:
go run . [flags] "<encoded-string>"

Flags:
-h, --help	Show this help message
-stdin		Read input from standard input instead of an argument
-encoded	Encode plain art into RLE groups instead of decoding
-opt		Only wrap runs in encode mode when shorter than raw text
-blink      Animate the output by blinking characters`)

	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 1
		}
		return 1
	}

	if useStdin || encoded || opt {
		if fs.NArg() != 0 {
			fs.Usage()
			return 1
		} else {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				os.Stderr.WriteString("Error\n")
				return 1
			} else {
				input = string(data)
			}
		}
	} else {
		if fs.NArg() != 1 {
			fs.Usage()
			return 1
		} else {
			input = fs.Arg(0)
		}
	}
	output := ""
	if encoded || opt {
		outputEn, err := Encode(input, opt)
		if err != nil {
			os.Stderr.WriteString("Error\n")
			return 1
		}
		output = outputEn
	} else {
		outputDec, err := Decode(input)
		if err != nil {
			os.Stderr.WriteString("Error\n")
			return 1
		}
		output = outputDec

	}

	fmt.Print("\033[H\033[2J")

	fmt.Println(output)

	return 0

}
