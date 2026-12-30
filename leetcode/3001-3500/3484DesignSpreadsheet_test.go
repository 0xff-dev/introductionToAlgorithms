package leetcode

import "testing"

func TestLC3484Examples(t *testing.T) {
	state := Constructor3484(3)
	{
		got := state.GetValue("=5+7")
		var want int = 12
		if got != want {
			t.Fatalf("step 2 (getValue): got %v, want %v", got, want)
		}
	}
	state.SetCell("A1", 10)
	{
		got := state.GetValue("=A1+6")
		var want int = 16
		if got != want {
			t.Fatalf("step 4 (getValue): got %v, want %v", got, want)
		}
	}
	state.SetCell("B2", 15)
	{
		got := state.GetValue("=A1+B2")
		var want int = 25
		if got != want {
			t.Fatalf("step 6 (getValue): got %v, want %v", got, want)
		}
	}
	state.ResetCell("A1")
	{
		got := state.GetValue("=A1+B2")
		var want int = 15
		if got != want {
			t.Fatalf("step 8 (getValue): got %v, want %v", got, want)
		}
	}
}
