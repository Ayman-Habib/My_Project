package functions

import (
	"fmt"
	"regexp"
	"strings"
)

func HandleOnlyNewlines(text string) bool {
	match, _ := regexp.MatchString(`^(\\n)+$`, text)
	if match {
		count := strings.Count(text, `\n`)
		for i := 0; i < count; i++ {
			fmt.Println()
		}
		return true
	}
	return false
}
