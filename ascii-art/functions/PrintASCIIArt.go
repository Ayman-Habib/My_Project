package functions

import (
	"fmt"
	"strings"
)

// PrintASCIIArt prints the ASCII art representation of the given text using the provided ASCII art definitions.
// Each character in the text is replaced with its corresponding ASCII art representation.

func PrintASCIIArt(arts []ASCIIArt, text string) {
	textLines := strings.Split(text, "\\n")
	prevstr := ""
	for _, lineText := range textLines {
		if lineText == "" {
			if prevstr != "" {
				fmt.Println()
			}
		}
	}
	for _, lineText := range textLines {
		if lineText == "" {
			fmt.Println()
			continue
		}
		for line := 0; line < len(arts[0]); line++ {
			for _, char := range lineText {
				if char >= 32 && char <= 126 {
					artIndex := char - 32
					fmt.Print(arts[artIndex][line])
				} else {
					fmt.Print(strings.Repeat(" ", len(arts[0][line])))
				}
			}
			fmt.Println()
		}
		prevstr = lineText
	}
}
