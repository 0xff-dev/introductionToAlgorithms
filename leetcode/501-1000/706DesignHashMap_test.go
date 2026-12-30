package leetcode

import "testing"

func TestLC706Examples(t *testing.T) {
	state := Constructor706()
	state.Put(1, 1)
	state.Put(2, 2)
	{
		got := state.Get(1)
		var want int = 1
		if got != want {
			t.Fatalf("step 4 (get): got %v, want %v", got, want)
		}
	}
	{
		got := state.Get(3)
		var want int = -1
		if got != want {
			t.Fatalf("step 5 (get): got %v, want %v", got, want)
		}
	}
	state.Put(2, 1)
	{
		got := state.Get(2)
		var want int = 1
		if got != want {
			t.Fatalf("step 7 (get): got %v, want %v", got, want)
		}
	}
	state.Remove(2)
	{
		got := state.Get(2)
		var want int = -1
		if got != want {
			t.Fatalf("step 9 (get): got %v, want %v", got, want)
		}
	}
}
