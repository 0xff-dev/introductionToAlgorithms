package backtracking

import "fmt"

// 有一组数，是否可以找到和为某个值的几个数字
func dfs(index, sum, k int, nums []int) bool {
	if index == len(nums) {
		return sum == k
	}
	// 下一个选与不选的问题
	if dfs(index+1, sum, k, nums) {
		return true
	}

	if dfs(index+1, sum+nums[index], k, nums) {
		return true
	}

	return false
}

// return bytes subset
func subSetDfs(str []byte) {
	if len(str) == 0 {
		return
	}
	r := make([][]byte, 0)
	for length := 1; length <= len(str); length++ {
		subSet(str, 0, length, []byte{}, &r)
	}
	for idx, sub := range r {
		fmt.Printf("subset[%d]=%s\n", idx, string(sub))
	}
}

func subSet(str []byte, idx, length int, stack []byte, r *[][]byte) {
	if length == 0 {
		_copy := make([]byte, len(stack))
		copy(_copy, stack)
		*r = append(*r, _copy)
		return
	}

	if idx >= len(str) {
		return
	}

	// get
	stack = append(stack, str[idx])
	subSet(str, idx+1, length-1, stack, r)
	stack = stack[:len(stack)-1]
	subSet(str, idx+1, length, stack, r)
}
