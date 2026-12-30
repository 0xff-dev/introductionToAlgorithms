package sort

func MergeSort(nums []int) {
	if len(nums) < 2 {
		return
	}
	mergeSort(nums, make([]int, len(nums)))
}

func mergeSort(nums, buffer []int) {
	if len(nums) < 2 {
		return
	}

	mid := len(nums) / 2
	left, right := nums[:mid], nums[mid:]
	mergeSort(left, buffer[:mid])
	mergeSort(right, buffer[mid:])

	i, j, k := 0, 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			buffer[k] = left[i]
			i++
		} else {
			buffer[k] = right[j]
			j++
		}
		k++
	}
	k += copy(buffer[k:], left[i:])
	copy(buffer[k:], right[j:])
	copy(nums, buffer)
}
