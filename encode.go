package main

import (
	"strconv"
)

func Encode(input string) string {
	result := ""
		char := string(input[0])
		charCount := 1
		for i := 1; i < len(input); i++ {
			if string(input[i]) == char {

				charCount++
			}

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

		}

		return result
}
