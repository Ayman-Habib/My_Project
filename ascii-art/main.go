package main

import (
	"ascii-art/functions"
	"fmt"
	"os"
)

type ASCIIArt []string

// main function reads a text input from command line arguments and prints its ASCII art representation.
// It checks for the number of arguments, validates the input, reads the ASCII art definitions from

func main() {
	Args := os.Args[1:]
	if len(Args) != 1 {
		fmt.Println("Error: Invalid number of arguments.\nnumber of arguments passed", (len(os.Args) - 1), "expected 1.")
		return
	}
	text := Args[0]

	if text == "" {
		return
	}

	if !functions.IsASCII(text) {
		fmt.Println("Error: Text contains non-ASCII characters.")
		return
	}

	arts, err := functions.ReadASCIIArtFile("standard.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if functions.HandleOnlyNewlines(text) {
		return
	}
	functions.PrintASCIIArt(arts, text)
}
