package leetcode

import "testing"

func TestRand10(t *testing.T) {
	var counts [10]int
	for i := 0; i < 40; i++ {
		draws := []int{7, 7, i/7 + 1, i%7 + 1}
		used := 0
		got := rand10From(func() int {
			if used >= len(draws) {
				t.Fatal("rand10 did not accept a valid pair")
			}
			value := draws[used]
			used++
			return value
		})
		if used != 4 || got < 1 || got > 10 {
			t.Fatalf("draws %v produced %d using %d draws, want a valid result after rejecting the first pair", draws, got, used)
		}
		counts[got-1]++
	}
	for i, count := range counts {
		if count != 4 {
			t.Errorf("value %d occurs %d times in the accepted pairs, want 4", i+1, count)
		}
	}
}
