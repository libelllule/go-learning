package hamming

import "math/bits"

func hammingWeight(n int) int {
	// Алгоритм Брайана Кернигана (Brian Kernighan’s Algorithm)
	var count int
	for n != 0 {
		n &= (n - 1)
		count++
	}
	return count
}
func hammingWeightFirst(n int) int {
	var num int
	nInt64 := int64(n)
	for i := 0; i < 64; i++ {
		v := nInt64 & (1 << i)
		if v != 0 {
			num++
		}
	}
	return num
}

func hammingWeightSecond(n int) int {
	var count int
	for i := 0; i < bits.UintSize; i++ {
		if (n & (1 << i)) != 0 {
			count++
		}
	}
	return count
}

func hammingWeightThird(n int) int {
	var count int
	for n > 0 {
		count += n & 1
		n = n >> 1
	}
	return count
}
