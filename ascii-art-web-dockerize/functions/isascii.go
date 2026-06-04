package functions

func IsASCII(s string) bool {
	for _, r := range s {
		if r == '\n' {
			continue
		}
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}
