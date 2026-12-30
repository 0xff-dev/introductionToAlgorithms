package leetcode

import "testing"

func TestLC1865Examples(t *testing.T) {
	state := Constructor1865([]int{1, 1, 2, 2, 2, 3}, []int{1, 4, 5, 2, 5, 4})
	{
		got := state.Count(7)
		var want int = 8
		if got != want {
			t.Fatalf("step 2 (count): got %v, want %v", got, want)
		}
	}
	state.Add(3, 2)
	{
		got := state.Count(8)
		var want int = 2
		if got != want {
			t.Fatalf("step 4 (count): got %v, want %v", got, want)
		}
	}
	{
		got := state.Count(4)
		var want int = 1
		if got != want {
			t.Fatalf("step 5 (count): got %v, want %v", got, want)
		}
	}
	state.Add(0, 1)
	state.Add(1, 1)
	{
		got := state.Count(7)
		var want int = 11
		if got != want {
			t.Fatalf("step 8 (count): got %v, want %v", got, want)
		}
	}
}
