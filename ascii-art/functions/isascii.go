package functions

func IsASCII(s string) bool {
	for _, r := range s {
		if r > 127 || r < 32 {
			return false
		}
	}
	return true
}
