package main

import (
	"strconv"
)

func Encode(input string) string {
	result := ""
		char := string(input[0])
		char2 := string(input[0:2])
		charCount := 1
		char2Count := 1
		for i := 1; i < len(input); i++ {
			if string(input[i]) == char {

				charCount++
			}

			// this is only for repeating 1 char
			if string(input[i]) != char || i == len(input)-1 {
				if charCount <= 2 {
					switch charCount {
					case 1:
						result += char
					case 2:
						result += char + char
					}

				} else {

					result += "[" + strconv.Itoa(charCount) + " " + char + "]"
				}
				char = string(input[i])
				charCount = 1

			}

			// how about repeating 2 char
			if string(input[])

		}

		return result
}
