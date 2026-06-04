package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\t'
}

func toLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

func toUpper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

func startsWithVowelOrH(word []byte) bool {
	if len(word) == 0 {
		return false
	}
	c := toLower(word[0])
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' || c == 'h'
}

func hexToDecimal(s []byte) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n *= 16
		c := s[i]
		if c >= '0' && c <= '9' {
			n += int(c - '0')
		} else if c >= 'a' && c <= 'f' {
			n += int(c - 'a' + 10)
		} else if c >= 'A' && c <= 'F' {
			n += int(c - 'A' + 10)
		}
	}
	return n
}

func binToDecimal(s []byte) int {
	n := 0
	for i := 0; i < len(s); i++ {
		n *= 2
		if s[i] == '1' {
			n += 1
		}
	}
	return n
}

func isAlpha(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func containsRune(s string, c byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return true
		}
	}
	return false
}

func fixsecond(input []byte) []byte {
	punctuations := ".,!?:;"
	basicQuotes := "'\"“‘"
	result := []byte{}
	n := len(input)

	i := 0
	for i < n {
		c := input[i]
		result = append(result, c)

		if containsRune(punctuations, c) {

			j := i + 1 //نتحقق مما إذا كانت هناك عدة علامات ترقيم متتالية، مثل "!!" أو "..."
			for j < n && containsRune(punctuations, input[j]) {
				result = append(result, input[j]) //نستمر في إضافتها إلى result حتى ينتهي تسلسل علامات الترقيم.
				j++
			}
			i = j - 1

			if i+1 < n {
				next := input[i+1]                   // إذا لم نصل إلى نهاية النص، نأخذ الحرف التالي بعد علامات الترقيم
				if containsRune(basicQuotes, next) { // إذا كان الحرف التالي اقتباسًا، نضيف مسافة قبله
					result = append(result, ' ')
				} else if !isSpace(next) {
					result = append(result, ' ')
				}
			}
		}
		i++
	}
	return result
}

func fixbasic(input []byte) []byte {
	punctuations := ".,!?:;"
	quotes := "'\"“”‘’"
	n := len(input)
	result := []byte{}

	i := 0
	for i < n {
		c := input[i]

		if containsRune(punctuations, c) {
			start := i
			for i+1 < n && containsRune(punctuations, input[i+1]) { //جمع عدة علامات ترقيم متتالية
				i++
			}
			for len(result) > 0 && isSpace(result[len(result)-1]) {
				result = result[:len(result)-1] //حذف الفراغات قبل علامة الترقيم
			}
			result = append(result, input[start:i+1]...) //ضيف كل علامات الترقيم التي وجدناها دفعة واحدة إلى result

			nextIndex := i + 1 //إذا كان الحرف التالي بعد علامات الترقيم ليس فراغًا، ولا ترقيمًا، ولا اقتباسًا، نُضيف فراغًا.
			if nextIndex < n && !isSpace(input[nextIndex]) && !containsRune(punctuations, input[nextIndex]) && !containsRune(quotes, input[nextIndex]) {
				result = append(result, ' ')
			}

			i++
			continue
		}

		if containsRune(quotes, c) {
			result = append(result, c)

			j := i + 1
			for j < n && isSpace(input[j]) { //نتخطى أي فراغات بعد الاقتباس
				j++
			}
			if j < n && isAlpha(input[j]) { // إذا وجدنا بعد الاقتباس كلمة تبدأ بحرف، نحرك المؤشر i
				i = j - 1
			}
			i++
			continue
		}

		result = append(result, c)
		i++
	}

	for len(result) > 0 && isSpace(result[len(result)-1]) { //نحذف فراغ في نهاية result
		result = result[:len(result)-1]
	}

	return result
}

func parseNumber(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		return 0, false
	}
	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i++
	}
	n := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	if neg {
		n = -n
	}
	return n, true
}

func isTxtFile(filename string) bool {
	suffix := ".txt"
	if len(filename) < len(suffix) {
		return false
	}

	j := len(suffix) - 1
	for i := len(filename) - 1; i >= 0 && j >= 0; i-- {
		if filename[i] != suffix[j] {
			return false
		}
		j--
	}
	return true
}

func isASCII(s []byte) bool {
	for _, c := range s {
		if c > 127 {
			return false
		}
	}
	return true
}

func applyCaseTransformation(word []byte, tag string) {
	switch tag {
	case "(low)":
		for i := 0; i < len(word); i++ {
			word[i] = toLower(word[i])
		}
	case "(up)":
		for i := 0; i < len(word); i++ {
			word[i] = toUpper(word[i])
		}
	case "(cap)":
		if len(word) > 0 {
			word[0] = toUpper(word[0])
			for i := 1; i < len(word); i++ {
				word[i] = toLower(word[i])
			}
		}
	}
}

var validCmd = regexp.MustCompile(`^\s*(up|low|cap)(\s*,\s*-?\d+)?\s*$|^\s*hex\s*$|^\s*bin\s*$`)

func main() {
	input := os.Args[1:]

	if len(input) != 2 {
		fmt.Println("error1")
		return
	}

	infile := input[0]
	outfile := input[1]

	if !isTxtFile(infile) {
		fmt.Println("Error: input file must end with .txt")
		return
	}

	if !isTxtFile(outfile) {
		fmt.Println("Error: output file must end with .txt")
		return
	}

	data, err := os.ReadFile(infile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	if !isASCII(data) {
		fmt.Println("not ascii")
	}

	lines := strings.Split(string(data), "\n") //يقسم محتوى الملف إلى أسطر بناءً على علامة السطر الجديد
	var finalLines [][]byte

	for _, line := range lines {
		re := regexp.MustCompile(`[a-zA-Z0-9']+|\([^\(\)]*\)|[.,!?:;'"“”‘’]+`) //تقسيم السطر إلى كلمات، أو أوامر، أو علامات ترقيم.
		matches := re.FindAll([]byte(line), -1)
		var words [][]byte
		for _, m := range matches {
			words = append(words, m)
		}

		allCommands := true // يتحقق إن كان كل محتوى السطر عبارة عن أوامر
		for _, w := range words {
			s := string(w)
			if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
				cmd := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "("), ")"))
				if !validCmd.MatchString(cmd) {
					allCommands = false
					break
				}
			} else {
				allCommands = false
				break
			}
		}
		if allCommands && len(words) > 0 {
			fmt.Println("Error you only wrote command without any valid input")
			return
		}

		mergedWords := [][]byte{}
		i := 0
		for i < len(words) {
			w := string(words[i])
			if strings.HasPrefix(w, "(") && strings.Contains(w, ",") && !strings.HasSuffix(w, ")") && i+1 < len(words) {
				next := string(words[i+1])
				if strings.HasSuffix(next, ")") {
					combined := w + " " + next
					mergedWords = append(mergedWords, []byte(combined))
					i += 2
					continue
				}
			}
			mergedWords = append(mergedWords, words[i])
			i++
		}
		words = mergedWords

		var out [][]byte
		i = 0
		for i < len(words) {
			w := words[i]
			l := len(w)

			if l >= 5 && string(w[l-5:]) == "(hex)" && len(out) > 0 {
				val := hexToDecimal(out[len(out)-1])
				out[len(out)-1] = []byte(fmt.Sprintf("%d", val))
			} else if l >= 5 && string(w[l-5:]) == "(bin)" && len(out) > 0 {
				val := binToDecimal(out[len(out)-1])
				out[len(out)-1] = []byte(fmt.Sprintf("%d", val))
			} else {
				str := string(w)
				if strings.HasPrefix(str, "(") && strings.HasSuffix(str, ")") {
					cmd := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(str, "("), ")"))
					if validCmd.MatchString(cmd) {
						strTrim := cmd
						if strings.Contains(strTrim, ",") {
							parts := strings.SplitN(strTrim, ",", 2)
							if len(parts) == 2 {
								tag := strings.TrimSpace(parts[0])
								numStr := strings.TrimSpace(parts[1])
								count, ok := parseNumber(numStr)
								if !ok || count <= 0 {
									fmt.Printf("Error: Invalid count for %s: %s\n", tag, numStr)
									return
								}
								if count > len(out) {
									fmt.Printf("Error: Count %d for %s is greater than the number of words (%d)\n", count, tag, len(out))
									return
								}
								tagWithParens := "(" + tag + ")"
								for k := len(out) - count; k < len(out); k++ {
									applyCaseTransformation(out[k], tagWithParens)
								}
							}
						} else {
							tag := strings.TrimSpace(strTrim)
							tagWithParens := "(" + tag + ")"
							if tag == "hex" && len(out) > 0 {
								val := hexToDecimal(out[len(out)-1])
								out[len(out)-1] = []byte(fmt.Sprintf("%d", val))
							} else if tag == "bin" && len(out) > 0 {
								val := binToDecimal(out[len(out)-1])
								out[len(out)-1] = []byte(fmt.Sprintf("%d", val))
							} else if tag == "up" || tag == "low" || tag == "cap" {
								if len(out) > 0 {
									applyCaseTransformation(out[len(out)-1], tagWithParens)
								}
							}
						}
					} else {
						out = append(out, w)
					}
				} else {
					out = append(out, w)
				}
			}
			i++
		}

		for i := 0; i < len(out)-1; i++ {
			w := string(out[i])
			next := out[i+1]
			wStripped := strings.Trim(w, "'\"")
			if (wStripped == "a" || wStripped == "A") && startsWithVowelOrH(next) {
				if w == "A" || w == "'A" || w == "\"A" {
					out[i] = []byte(strings.Replace(w, wStripped, "An", 1))
				} else {
					out[i] = []byte(strings.Replace(w, wStripped, "an", 1))
				}
			}
		}

		rawResult := []byte{}
		for i, w := range out {
			if i > 0 {
				rawResult = append(rawResult, ' ')
			}
			rawResult = append(rawResult, w...)
		}

		finalResult := fixbasic(rawResult)
		finalResult2 := fixsecond(finalResult)

		reQuotes := regexp.MustCompile(`' *([^']*?) *'`)
		finalResult2 = reQuotes.ReplaceAll(finalResult2, []byte("'$1'"))
		reDQuotes := regexp.MustCompile(`" *([^"]*?) *"`)
		finalResult2 = reDQuotes.ReplaceAll(finalResult2, []byte("\"$1\""))

		finalLines = append(finalLines, finalResult2)
	}

	output := []byte(strings.Join(func(lines [][]byte) []string {
		s := make([]string, len(lines))
		for i, l := range lines {
			s[i] = string(l)
		}
		return s
	}(finalLines), "\n"))

	err = os.WriteFile(outfile, output, 0644)
	if err != nil {
		fmt.Println("Error writing output:", err)
	}
}
