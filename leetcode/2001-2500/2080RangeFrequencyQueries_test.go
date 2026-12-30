package leetcode

import "testing"

func TestLC2080Examples(t *testing.T) {
	state := Constructor2080([]int{12, 33, 4, 56, 22, 2, 34, 33, 22, 12, 34, 56})
	{
		got := state.Query(1, 2, 4)
		var want int = 1
		if got != want {
			t.Fatalf("step 2 (query): got %v, want %v", got, want)
		}
	}
	{
		got := state.Query(0, 11, 33)
		var want int = 2
		if got != want {
			t.Fatalf("step 3 (query): got %v, want %v", got, want)
		}
	}
}
