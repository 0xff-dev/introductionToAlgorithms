package leetcode

func pancakeSort(arr []int) []int {
	var ret []int
	n := len(arr)
	rev := func(s, e int) {
		for i, j := s, e; i < j; i, j = i+1, j-1 {
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	for right := n - 1; right > 0; right-- {
		// find maxItem
		maxIndex := right
		for prev := right - 1; prev >= 0; prev-- {
			if arr[prev] > arr[maxIndex] {
				maxIndex = prev
			}
		}
		if maxIndex == right {
			continue
		}

		if maxIndex > 0 {
			rev(0, maxIndex)
			ret = append(ret, maxIndex+1)
		}
		rev(0, right)
		ret = append(ret, right+1)
	}
	return ret
}
