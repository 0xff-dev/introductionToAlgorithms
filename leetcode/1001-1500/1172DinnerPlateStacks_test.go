package leetcode

import "testing"

func TestLC1172Examples(t *testing.T) {
	state := Constructor1172(2)
	state.Push(1)
	state.Push(2)
	state.Push(3)
	state.Push(4)
	state.Push(5)
	{
		got := state.PopAtStack(0)
		var want int = 2
		if got != want {
			t.Fatalf("step 7 (popAtStack): got %v, want %v", got, want)
		}
	}
	state.Push(20)
	state.Push(21)
	{
		got := state.PopAtStack(0)
		var want int = 20
		if got != want {
			t.Fatalf("step 10 (popAtStack): got %v, want %v", got, want)
		}
	}
	{
		got := state.PopAtStack(2)
		var want int = 21
		if got != want {
			t.Fatalf("step 11 (popAtStack): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 5
		if got != want {
			t.Fatalf("step 12 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 4
		if got != want {
			t.Fatalf("step 13 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 3
		if got != want {
			t.Fatalf("step 14 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = 1
		if got != want {
			t.Fatalf("step 15 (pop): got %v, want %v", got, want)
		}
	}
	{
		got := state.Pop()
		var want int = -1
		if got != want {
			t.Fatalf("step 16 (pop): got %v, want %v", got, want)
		}
	}
}
