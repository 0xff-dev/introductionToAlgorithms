package leetcode

import "testing"

func TestLC2526Examples(t *testing.T) {
	state := Constructor2526(4, 3)
	{
		got := state.Consec(4)
		var want bool = false
		if got != want {
			t.Fatalf("step 2 (consec): got %v, want %v", got, want)
		}
	}
	{
		got := state.Consec(4)
		var want bool = false
		if got != want {
			t.Fatalf("step 3 (consec): got %v, want %v", got, want)
		}
	}
	{
		got := state.Consec(4)
		var want bool = true
		if got != want {
			t.Fatalf("step 4 (consec): got %v, want %v", got, want)
		}
	}
	{
		got := state.Consec(3)
		var want bool = false
		if got != want {
			t.Fatalf("step 5 (consec): got %v, want %v", got, want)
		}
	}
}
