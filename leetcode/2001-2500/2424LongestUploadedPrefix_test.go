package leetcode

import "testing"

func TestLC2424Examples(t *testing.T) {
	state := Constructor2424(4)
	state.Upload(3)
	{
		got := state.Longest()
		var want int = 0
		if got != want {
			t.Fatalf("step 3 (longest): got %v, want %v", got, want)
		}
	}
	state.Upload(1)
	{
		got := state.Longest()
		var want int = 1
		if got != want {
			t.Fatalf("step 5 (longest): got %v, want %v", got, want)
		}
	}
	state.Upload(2)
	{
		got := state.Longest()
		var want int = 3
		if got != want {
			t.Fatalf("step 7 (longest): got %v, want %v", got, want)
		}
	}
}
