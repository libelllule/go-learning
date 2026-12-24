package validanagram

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	charMap := make(map[rune]int, 26)
	for _, char := range s {
		charMap[char]++
	}
	for _, char := range t {
		charMap[char]--
	}
	for _, val := range charMap {
		if val != 0 {
			return false
		}
	}
	return true
}

// В Go при обращении к несуществующему ключу словарь возвращает нулевое значение типа.

func isAnagramIdiomatic(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var charList [26]int
	for i, char := range s {
		charList[char-'a']++
		charList[t[i]-'a']--
	}
	for _, val := range charList {
		if val != 0 {
			return false
		}
	}
	return true
}
func isAnagramSecond(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var charList [26]int
	for _, char := range s {
		charList[char-'a']++
	}
	for _, char := range t {
		charList[char-'a']--
	}
	for _, val := range charList {
		if val != 0 {
			return false
		}
	}
	return true
}

// В Go при обращении к несуществующему ключу словарь возвращает нулевое значение типа.
