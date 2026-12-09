package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string) int {
	input := ""
	var useStdin bool
	var encoded bool
	var opt bool
	var blink bool
	var setColor string

	var Reset = "\033[0m"
	var Red = "\033[31m"
	var Green = "\033[32m"
	var Yellow = "\033[33m"
	var Blue = "\033[34m"

	fs := flag.NewFlagSet("art-decoder", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	fs.BoolVar(&useStdin, "stdin", false, "Read input from standard input")
	fs.BoolVar(&encoded, "encoded", false, "Encode plain art")
	fs.BoolVar(&opt, "opt", false, "Optimize the encoding")
	fs.BoolVar(&blink, "blink", false, "Blinking output")
	fs.StringVar(&setColor, "setcolor", "", "Output text color")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage:
go run . [flags] "<encoded-string>"

Flags:
-h, --help	Show this help message
-stdin		Read input from standard input instead of an argument
-encoded	Encode plain art into RLE groups instead of decoding
-opt		Only wrap runs in encode mode when shorter than raw text
-setcolor	Set output text color (`+Red+`red`+Reset+`, `+Green+`green`+Reset+`, `+Yellow+`yellow`+Reset+`, `+Blue+`blue`+Reset+`)`)

	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 1
		}
		return 1
	}

	strings.ToLower(strings.TrimSpace(setColor))

	if setColor != "" {
		setColor = strings.ToLower(strings.TrimSpace(setColor))
		switch setColor {
		case "red", "green", "yellow", "blue":
		default:
			fmt.Fprintln(os.Stderr, "Error: invalid color (allowed: red, green, yellow, blue)")
			return 1
		}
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

	startColor, resetColor := "", ""

	if setColor != "" {
		resetColor = Reset
		switch setColor {
		case "red":
			startColor = Red
		case "green":
			startColor = Green
		case "yellow":
			startColor = Yellow
		case "blue":
			startColor = Blue
		}
	}

	fmt.Print("\033[H\033[2J")

	fmt.Println(startColor + output + resetColor)

	return 0

}
