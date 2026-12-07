package int32

func reverseBitsMyFirst(n int) int {
	var bufer int32
	for i := 0; i < 32; i++ {
		v := n & (1 << i)
		if v != 0 {
			bufer = bufer | (int32(1 << (31 - i)))
		}
	}
	return int(bufer)
}
func reverseBitsMySecond(n int) int {
	var bufer int32
	for i := 0; i < 32; i++ {
		v := n & 1
		n = n >> 1
		bufer = bufer << 1
		bufer = bufer | int32(v)
	}
	return int(bufer)
}
func reverseBitsOpt(n int) int {
	var x uint32
	x = uint32(n)
	x = ((x & 0xFFFF0000) >> 16) | ((x & 0x0000FFFF) << 16)
	x = ((x & 0xFF00FF00) >> 8) | ((x & 0x00FF00FF) << 8)
	x = ((x & 0xF0F0F0F0) >> 4) | ((x & 0x0F0F0F0F) << 4)
	x = ((x & 0xCCCCCCCC) >> 2) | ((x & 0x33333333) << 2)
	x = ((x & 0xAAAAAAAA) >> 1) | ((x & 0x55555555) << 1)
	return int(int32(x))
}
