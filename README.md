# Art Decoder

A command line tool which can convert encoded strings into text-based art. This tool reads either the input from terminal or a text-based input file and displays the result on the terminal. This tool works for repeating 1 and 2 characters only.

## Table of contents
- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [Project structure](#project-structure)
- [Bonus features](#bonus-features)

## Features

- **Art Decoder:** Converts a run length encoded plain text into a text-based art.

- **Error Handling:** Validates the input if the count number is valid, the string is not empty, or the square brackets are balanced.


## Installation

Through Gitea:
```bash
git clone https://gitea.kood.tech/stefanuswirdatmadja/decoder.git
cd decoder
go build -o decoder
```

Through Github:
```bash
git clone https://github.com/stevearinno/art-decoder.git
cd decoder
go build -o decoder
```

## Usage

Ensure you have Go installed (version 1.25 or higher is recommended).

```bash
go run . [flags] "<encoded-string>"
```
or

```bash
go run . [flags] < input-file.txt
```

### Flags

``-h``, ``--help``:	Displays the usage information
``-stdin``: Read input from standard input instead of an argument
``-encoded``: Encode plain art into RLE groups instead of decoding
``-opt``: Only wrap runs in encode mode when shorter than raw text


## Project structure

```
.
├── go.mod
├── main.go                  # Main file, reads input arguments, arguments passing
├── art-decoder.go           # Arguments checking, input validator, and flag handling
├── decode.go                # Validates the input and parse each group into a full plain art text
├── encode.go                # Reads the input and apply run length encoding to the plain art text
├── decode_test.go           # Unit tests for decoding logic
└── encode_test.go           # Unit tests for endcoding logic
```

## Bonus features

1. **File Input:** Enters a text file containing encoded plain text and displays the decoded text-based art.

2. **Art Encoder:** Reads a file containing a text-based art file and displays the encoded plain text on the terminal.

3. **Optimized Encoder:** Optimizes the encoded plain text by choosing the shorter version between encoded vs decoded to save space in the encoding result.

4. **Progress Bar:** The airplane animation is used for showing the progress to the user. When the error happens, the animation of crash icon is displayed with the error text.


## Credits

Stefanus Wirdatmadja - ``k-swirdat``

Gitea: [stefanuswirdatmadja](https://gitea.kood.tech/stefanuswirdatmadja)

Github: [stevearinno](https://github.com/stevearinno)
