package sort

// 只适合值域较小的非负整数。
func CountingSort(nums []int) []int {
	largest := -1
	for _, value := range nums {
		largest = max(largest, value)
	}

	counts := make([]int, largest+1)
	for _, value := range nums {
		counts[value]++
	}
	for i := 1; i < len(counts); i++ {
		counts[i] += counts[i-1]
	}

	result := make([]int, len(nums))
	for i := len(nums) - 1; i >= 0; i-- {
		value := nums[i]
		counts[value]--
		result[counts[value]] = value
	}
	return result
}
