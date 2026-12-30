package leetcode

import "testing"

func TestLC2034Examples(t *testing.T) {
	state := Constructor2034()
	state.Update(1, 10)
	state.Update(2, 5)
	{
		got := state.Current()
		var want int = 5
		if got != want {
			t.Fatalf("step 4 (current): got %v, want %v", got, want)
		}
	}
	{
		got := state.Maximum()
		var want int = 10
		if got != want {
			t.Fatalf("step 5 (maximum): got %v, want %v", got, want)
		}
	}
	state.Update(1, 3)
	{
		got := state.Maximum()
		var want int = 5
		if got != want {
			t.Fatalf("step 7 (maximum): got %v, want %v", got, want)
		}
	}
	state.Update(4, 2)
	{
		got := state.Minimum()
		var want int = 2
		if got != want {
			t.Fatalf("step 9 (minimum): got %v, want %v", got, want)
		}
	}
}
