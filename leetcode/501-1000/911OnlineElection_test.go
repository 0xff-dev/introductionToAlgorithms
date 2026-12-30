package leetcode

import "testing"

func TestLC911Examples(t *testing.T) {
	state := Constructor911([]int{0, 1, 1, 0, 0, 1, 0}, []int{0, 5, 10, 15, 20, 25, 30})
	{
		got := state.Q(3)
		var want int = 0
		if got != want {
			t.Fatalf("step 2 (q): got %v, want %v", got, want)
		}
	}
	{
		got := state.Q(12)
		var want int = 1
		if got != want {
			t.Fatalf("step 3 (q): got %v, want %v", got, want)
		}
	}
	{
		got := state.Q(25)
		var want int = 1
		if got != want {
			t.Fatalf("step 4 (q): got %v, want %v", got, want)
		}
	}
	{
		got := state.Q(15)
		var want int = 0
		if got != want {
			t.Fatalf("step 5 (q): got %v, want %v", got, want)
		}
	}
	{
		got := state.Q(24)
		var want int = 0
		if got != want {
			t.Fatalf("step 6 (q): got %v, want %v", got, want)
		}
	}
	{
		got := state.Q(8)
		var want int = 1
		if got != want {
			t.Fatalf("step 7 (q): got %v, want %v", got, want)
		}
	}
}
