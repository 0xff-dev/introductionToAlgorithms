package leetcode

import (
	"math/rand"
	"slices"
	"testing"
)

func TestMinimumPairRemoval(t *testing.T) {
	checkMinimumPairRemoval(t, minimumPairRemoval)
}

func checkMinimumPairRemoval(t *testing.T, solve func([]int) int) {
	t.Helper()
	random := rand.New(rand.NewSource(3507))
	for range 300 {
		nums := make([]int, random.Intn(8)+1)
		for i := range nums {
			nums[i] = random.Intn(9) - 4
		}
		remaining := slices.Clone(nums)
		want := 0
		for !slices.IsSorted(remaining) {
			chosen := 0
			for i := 1; i+1 < len(remaining); i++ {
				if remaining[i]+remaining[i+1] < remaining[chosen]+remaining[chosen+1] {
					chosen = i
				}
			}
			remaining[chosen] += remaining[chosen+1]
			remaining = slices.Delete(remaining, chosen+1, chosen+2)
			want++
		}
		if got := solve(slices.Clone(nums)); got != want {
			t.Fatalf("minimum pair removals for %v = %d, want %d", nums, got, want)
		}
	}
}
