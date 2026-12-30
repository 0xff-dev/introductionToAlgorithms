package sort

import (
	"math/bits"
	"slices"
)

const (
	signMask uint = 1 << (bits.UintSize - 1)
	byteMask uint = 0xff
	numBytes      = bits.UintSize / 8
)

func RadixSort(nums []int, desc bool) {
	n := len(nums)
	if n <= 1 {
		return
	}

	for i := range nums {
		k := uint(nums[i]) ^ signMask
		if desc {
			k = ^k
		}
		nums[i] = int(k)
	}

	buf := make([]int, n)
	for shift := 0; shift < numBytes*8; shift += 8 {
		var count [256]int
		for _, k := range nums {
			bucket := (uint(k) >> shift) & byteMask
			count[bucket]++
		}
		for i := 1; i < 256; i++ {
			count[i] += count[i-1]
		}
		// 0, 1, 2, 3, 4, 5
		// 2, 3, 1, 2, 1, 1
		// 2, 5, 6, 8, 9, 10
		for i := range slices.Backward(nums) {
			bucket := (uint(nums[i]) >> shift) & byteMask
			count[bucket]--
			buf[count[bucket]] = nums[i]
		}
		copy(nums, buf)
	}

	for i := range nums {
		k := uint(nums[i])
		if desc {
			k = ^k
		}
		nums[i] = int(k ^ signMask)
	}
}
