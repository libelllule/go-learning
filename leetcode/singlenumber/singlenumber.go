package singlenumber

func singleNumber(nums []int) int {
	numMap := make(map[int]int)
	for _, v := range nums {
		numMap[v]++
	}
	for k, v := range numMap {
		if v == 1 {
			return k
		}
	}
	return 0
}
func singleNumberXOR(nums []int) int {
	var x int
	for _, v := range nums {
		x ^= v
	}
	return x
}
