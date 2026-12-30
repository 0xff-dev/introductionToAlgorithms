package leetcode

import (
	"math/rand"
	"testing"
)

func TestCountMajoritySubarrays(t *testing.T) {
	checkMajoritySubarrays(t, func(nums []int, target int) int64 {
		return int64(countMajoritySubarrays(nums, target))
	})
}

func checkMajoritySubarrays(t *testing.T, solve func([]int, int) int64) {
	t.Helper()
	random := rand.New(rand.NewSource(3737))
	for range 200 {
		nums := make([]int, random.Intn(12)+1)
		for i := range nums {
			nums[i] = random.Intn(3) + 1
		}
		target := random.Intn(3) + 1
		var want int64
		for left := range nums {
			matches := 0
			for right := left; right < len(nums); right++ {
				if nums[right] == target {
					matches++
				}
				if 2*matches > right-left+1 {
					want++
				}
			}
		}
		if got := solve(nums, target); got != want {
			t.Fatalf("majority subarrays for %v and target %d = %d, want %d", nums, target, got, want)
		}
	}
}
