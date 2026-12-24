package leetcode

func countDigitOccurrences(nums []int, digit int) int {
	var ret int
	cnt := func(n int) int {
		c := 0
		for ; n > 0; n /= 10 {
			if n%10 == digit {
				c++
			}
		}
		return c
	}
	for _, n := range nums {
		ret += cnt(n)
	}
	return ret
}
