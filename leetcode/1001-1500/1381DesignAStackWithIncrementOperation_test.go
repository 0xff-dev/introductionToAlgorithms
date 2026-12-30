package leetcode

import "testing"

func TestLC1381Examples(t *testing.T) {
	state := Constructor1381(3)
	state.Push(1)
	state.Push(2)
	{
		got := state.Pop()
		var want int = 2
		if got != want {
			t.Fatalf("step 4 (pop): got %v, want %v", got, want)
		}
	}
	state.Push(2)
	state.Push(3)
	state.Push(4)
	state.Increment(5, 100)
	state.Increment(2, 100)
	{
		got := state.Pop()
		var want int = 103
		if got != want {
			t.Fatalf("step 10 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 202
		if got != want {
			t.Fatalf("step 11 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 201
		if got != want {
			t.Fatalf("step 12 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = -1
		if got != want {
			t.Fatalf("step 13 (pop): got %v, want %v", got, want)
		}
	}
}
