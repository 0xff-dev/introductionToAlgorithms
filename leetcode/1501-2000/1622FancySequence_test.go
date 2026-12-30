package leetcode

import "testing"

func TestLC1622Examples(t *testing.T) {
	state := Constructor1622()
	state.Append(2)
	state.AddAll(3)
	state.Append(7)
	state.MultAll(2)
	{
		got := state.GetIndex(0)
		var want int = 10
		if got != want {
			t.Fatalf("step 6 (getIndex): got %v, want %v", got, want)
		}
	}
	state.AddAll(3)
	state.Append(10)
	state.MultAll(2)
	{
		got := state.GetIndex(0)
		var want int = 26
		if got != want {
			t.Fatalf("step 10 (getIndex): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetIndex(1)
		var want int = 34
		if got != want {
			t.Fatalf("step 11 (getIndex): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetIndex(2)
		var want int = 20
		if got != want {
			t.Fatalf("step 12 (getIndex): got %v, want %v", got, want)
		}
	}
}
