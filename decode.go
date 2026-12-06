package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func run(args []string) int {
	input := ""
	var useStdin bool
	var encoded bool
	var opt bool

	fs := flag.NewFlagSet("art-decoder", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	fs.BoolVar(&useStdin, "stdin", false, "Read input from standard input")
	fs.BoolVar(&encoded, "encoded", false, "Encode plain art")
	fs.BoolVar(&opt, "opt", false, "Optimize the encoding")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `Usage:
go run . [flags] "<encoded-string>"

Flags:
-h, --help	Show this help message
-stdin		Read input from standard input instead of an argument
-encoded	Encode plain art into RLE groups instead of decoding
-opt		Only wrap runs in encode mode when shorter than raw tex`)

	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 1
		}
		return 1
	}

	fmt.Println(opt)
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
	if encoded || useStdin || opt {
		output = Encode(input, opt)
	} else {

		outputDec, err := Decode(input)
		output = outputDec
		if err != nil {
			os.Stderr.WriteString("Error\n")
			return 1
		}
	}

	// fmt.Print("\033[H\033[2J")
	fmt.Println(output)

	return 0

}

func Decode(input string) (string, error) {

	result := ""

	if strings.Count(input, "[") != strings.Count(input, "]") {
		return result, errors.New("unbalanced amout of brackets")
	}

	for strings.Contains(input, "[") && strings.Contains(input, "]") {

		idxOpenBr := strings.Index(input, "[")
		idxCloseBr := strings.Index(input, "]")

		if idxCloseBr < idxOpenBr {
			return input, errors.New("wrong place for close bracket")
		} else {

			if idxOpenBr == 0 {
				groupPart, err := parseGroup(input[idxOpenBr : idxCloseBr+1])
				if err != nil {
					return result, err
				}
				result += groupPart
				input = input[idxCloseBr+1:]

			} else {
				result += string(input[0])
				input = input[1:]

			}

		}

	}

	result += input
	return result, nil

}

func parseGroup(raw string) (string, error) {

	raw = raw[1 : len(raw)-1]
	trimmedRaw := strings.TrimSpace(raw)
	if trimmedRaw == "" {
		return raw, errors.New("empty group")
	}
	if strings.Contains(raw, "[") {
		return raw, errors.New("illegal char inside bracket")
	}
	if !strings.Contains(trimmedRaw, " ") {
		return raw, errors.New("no string")
	}
	idxSpace := strings.Index(raw, " ")
	if idxSpace <= 0 {
		return raw, errors.New("missing space separator")
	}

	// if string(raw[idxSpace+1]) == " "&& len(raw) != idxSpace+2{
	// 	fmt.Printf("\"%v\"",raw)
	// 	fmt.Println(len(raw))
	// 	fmt.Println(idxSpace)
	// 	fmt.Println("test")
	// 	return raw, errors.New("more than one space as separator")
	// }

	count, err := strconv.Atoi(raw[:idxSpace])
	if err != nil || count <= 0 {
		return raw, errors.New("invalid count")
	}
	str := raw[idxSpace+1:]

	return strings.Repeat(str, count), nil

}
