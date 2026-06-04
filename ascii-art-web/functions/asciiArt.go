package functions

import (
	"fmt"
)

// main function reads a text input from command line arguments and prints its ASCII art representation.
// It checks for the number of arguments, validates the input, reads the ASCII art definitions from

func Ascii(text, file string) string {
	arts, err := ReadASCIIArtFile(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return ""
	}

	if HandleOnlyNewlines(text) {
		return ""
	}
	return PrintASCIIArt(arts, text)
}
