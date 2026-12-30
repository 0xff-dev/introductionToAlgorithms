package leetcode

import "testing"

func TestBeautifulArray(t *testing.T) {
	for _, n := range []int{1, 2, 4, 5, 11, 24} {
		got := beautifulArray(n)
		if len(got) != n {
			t.Fatalf("beautifulArray(%d) = %v, wrong length", n, got)
		}
		position := make(map[int]int, n)
		for index, value := range got {
			if _, exists := position[value]; exists || value < 1 || value > n {
				t.Fatalf("%v is not a permutation of 1 through %d", got, n)
			}
			position[value] = index
		}
		for i := range got {
			for j := i + 1; j < n; j++ {
				sum := got[i] + got[j]
				if sum%2 == 0 {
					middle := position[sum/2]
					if i < middle && middle < j {
						t.Fatalf("%v has an arithmetic progression at indices %d, %d, %d", got, i, middle, j)
					}
				}
			}
		}
	}
}
