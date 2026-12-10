package happynum

func isHappy(n int) bool {
	var nFast = n
	for n != 1 && nFast != 1 {
		n = sqr(n)
		nFast = sqr(sqr(nFast))
		if n != 1 && n == nFast {
			return false
		}
	}
	return true
}

func sqr(n int) int {
	var sum int
	for n != 0 {
		c := n % 10
		n = n / 10
		sum += c * c
	}
	return sum
}
