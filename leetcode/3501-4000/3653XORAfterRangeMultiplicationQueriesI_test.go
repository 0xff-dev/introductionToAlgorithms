package leetcode

import (
	"math/rand"
	"slices"
	"testing"
)

func TestXORAfterQueries(t *testing.T) {
	checkXORAfterQueries(t, xorAfterQueries)
}

func checkXORAfterQueries(t *testing.T, solve func([]int, [][]int) int) {
	t.Helper()
	const modulus int64 = 1_000_000_007
	random := rand.New(rand.NewSource(3653))
	for range 200 {
		nums := make([]int, random.Intn(30)+1)
		for i := range nums {
			nums[i] = random.Intn(100_000) + 1
		}
		queries := make([][]int, random.Intn(15)+1)
		for i := range queries {
			left := random.Intn(len(nums))
			right := left + random.Intn(len(nums)-left)
			queries[i] = []int{left, right, random.Intn(min(6, len(nums))) + 1, random.Intn(100_000) + 1}
		}
		want := 0
		for i, value := range nums {
			product := int64(value)
			for _, query := range queries {
				left, right, step, factor := query[0], query[1], query[2], query[3]
				if i >= left && i <= right && (i-left)%step == 0 {
					product = product * int64(factor) % modulus
				}
			}
			want ^= int(product)
		}
		if got := solve(slices.Clone(nums), queries); got != want {
			t.Fatalf("range multiplication XOR for %v and %v = %d, want %d", nums, queries, got, want)
		}
	}
}
