package main

import (
	"os"
)

func main() {

	args := os.Args

	code := run(args[1:])

	os.Exit(code)
}
