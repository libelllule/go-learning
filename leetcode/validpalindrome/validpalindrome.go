package validpalindrome

func isPalindromeMyWithNewString(s string) bool {
	l1 := len(s)
	var k int
	newString := make([]byte, len(s))
	for i := 0; i < l1; i++ {
		if s[i] <= 'Z' && s[i] >= 'A' {
			newString[k] = s[i] + 32
			k++
		}
		if (s[i] <= 'z' && s[i] >= 'a') || (s[i] <= '9' && s[i] >= '0') {
			newString[k] = s[i]
			k++
		}
	}
	for i := 0; i < k/2; i++ {
		if newString[i] != newString[k-1-i] {
			return false
		}
	}
	return true
}
func isPalindromeMyGoStyle(s string) bool {
	filtered := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c <= 'Z' && c >= 'A':
			filtered = append(filtered, c+32)
		case c <= 'z' && c >= 'a', c <= '9' && c >= '0':
			filtered = append(filtered, c)
		}
	}
	l := len(filtered)
	for i := 0; i < l/2; i++ {
		if filtered[i] != filtered[l-1-i] {
			return false
		}
	}
	return true
}
func isPalindromeTwoPointersMy(s string) bool {
	left, right := 0, len(s)-1
	for left < right {
		l := s[left]
		r := s[right]
		if !(l <= 'Z' && l >= 'A') && !(l <= 'z' && l >= 'a') && !(l >= '0' && l <= '9') {
			left++
			continue
		}
		if !(r <= 'Z' && r >= 'A') && !(r <= 'z' && r >= 'a') && !(r >= '0' && r <= '9') {
			right--
			continue
		}
		if l <= 'Z' && l >= 'A' {
			l = l + 'a' - 'A'
		}
		if r <= 'Z' && r >= 'A' {
			r = r + 'a' - 'A'
		}
		if l != r {
			return false
		}
		left++
		right--
	}
	return true
}
func isPalindromeTwoPointersGo(s string) bool {
	left, right := 0, len(s)-1
	for left < right {
		l := s[left]
		r := s[right]
		if !isAlphanumeric(l) {
			left++
			continue
		}
		if !isAlphanumeric(r) {
			right--
			continue
		}
		l = toLower(l)
		r = toLower(r)
		if l != r {
			return false
		}
		left++
		right--
	}
	return true
}
func isAlphanumeric(c byte) bool {
	return c <= 'Z' && c >= 'A' || c <= 'z' && c >= 'a' || c >= '0' && c <= '9'
}
func toLower(c byte) byte {
	if c <= 'Z' && c >= 'A' {
		c = c + 'a' - 'A'
	}
	return c
}
