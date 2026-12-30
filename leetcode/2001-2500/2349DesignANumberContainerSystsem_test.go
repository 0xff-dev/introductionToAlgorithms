package leetcode

import "testing"

func TestLC2349Examples(t *testing.T) {
	state := Constructor2349()
	{
		got := state.Find(10)
		var want int = -1
		if got != want {
			t.Fatalf("step 2 (find): got %v, want %v", got, want)
		}
	}
	state.Change(2, 10)
	state.Change(1, 10)
	state.Change(3, 10)
	state.Change(5, 10)
	{
		got := state.Find(10)
		var want int = 1
		if got != want {
			t.Fatalf("step 7 (find): got %v, want %v", got, want)
		}
	}
	state.Change(1, 20)
	{
		got := state.Find(10)
		var want int = 2
		if got != want {
			t.Fatalf("step 9 (find): got %v, want %v", got, want)
		}
	}
}
