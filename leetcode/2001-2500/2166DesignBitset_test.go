package leetcode

import "testing"

func TestLC2166Examples(t *testing.T) {
	state := Constructor2166(5)
	state.Fix(3)
	state.Fix(1)
	state.Flip()
	{
		got := state.All()
		var want bool = false
		if got != want {
			t.Fatalf("step 5 (all): got %v, want %v", got, want)
		}
	}
	state.Unfix(0)
	state.Flip()
	{
		got := state.One()
		var want bool = true
		if got != want {
			t.Fatalf("step 8 (one): got %v, want %v", got, want)
		}
	}
	state.Unfix(0)
	{
		got := state.Count()
		var want int = 2
		if got != want {
			t.Fatalf("step 10 (count): got %v, want %v", got, want)
		}
	}
	{
		got := state.ToString()
		var want string = "01010"
		if got != want {
			t.Fatalf("step 11 (toString): got %v, want %v", got, want)
		}
	}
}
