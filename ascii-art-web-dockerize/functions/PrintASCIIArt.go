package functions

import (
	"strings"
)

// PrintASCIIArt prints the ASCII art representation of the given text using the provided ASCII art definitions.
// Each character in the text is replaced with its corresponding ASCII art representation.

func PrintASCIIArt(arts []ASCIIArt, text string) string {
	out := ""
	textLines := strings.Split(text, "\n")
	for _, lineText := range textLines {
		if lineText == "" {
			out += "\n"
			continue
		}
		for line := 0; line < len(arts[0]); line++ {
			for _, char := range lineText {
				artIndex := char - 32
				out += (arts[artIndex][line])
			}
			out += "\n"
		}
	}
	return out
}
