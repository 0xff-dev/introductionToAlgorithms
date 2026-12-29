package sort

// CountSort returns a sorted copy of nums. Values must be nonnegative, with a
// maximum small enough for a count array indexed by value.
func CountSort(nums []int) []int {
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
