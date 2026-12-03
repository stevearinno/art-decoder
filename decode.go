package main

import (
	"errors"
	"flag"
	"fmt"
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
		if errors.Is(err, flag.ErrHelp) {
			return 1
		}
		return 1
	}

	if len(args) != 1 {
		fs.Usage()
		return 1
	}

	output, err := Decode(args[0])
	if err != nil {
		os.Stderr.WriteString("Error\n")
		return 1
	}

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
	return result, nil

}

func parseGroup(raw string) (string, error) {

	raw = raw[1 : len(raw)-1]
	if strings.TrimSpace(raw) == "" {
		return raw, errors.New("empty group")
	}
	if strings.Contains(raw, "[") {
		return raw, errors.New("illegal char inside bracket")
	}
	idxSpace := strings.Index(raw, " ")

	count, err := strconv.Atoi(raw[:idxSpace])
	if err != nil {
		return raw, err
	}
	str := raw[idxSpace+1:]

	return strings.Repeat(str, count), nil

}
