package leetcode

import "testing"

func TestLC622Examples(t *testing.T) {
	state := Constructor622(3)
	{
		got := state.EnQueue(1)
		var want bool = true
		if got != want {
			t.Fatalf("step 2 (enQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.EnQueue(2)
		var want bool = true
		if got != want {
			t.Fatalf("step 3 (enQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.EnQueue(3)
		var want bool = true
		if got != want {
			t.Fatalf("step 4 (enQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.EnQueue(4)
		var want bool = false
		if got != want {
			t.Fatalf("step 5 (enQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.Rear()
		var want int = 3
		if got != want {
			t.Fatalf("step 6 (Rear): got %v, want %v", got, want)
		}
	}
	{
		got := state.IsFull()
		var want bool = true
		if got != want {
			t.Fatalf("step 7 (isFull): got %v, want %v", got, want)
		}
	}
	{
		got := state.DeQueue()
		var want bool = true
		if got != want {
			t.Fatalf("step 8 (deQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.EnQueue(4)
		var want bool = true
		if got != want {
			t.Fatalf("step 9 (enQueue): got %v, want %v", got, want)
		}
	}
	{
		got := state.Rear()
		var want int = 4
		if got != want {
			t.Fatalf("step 10 (Rear): got %v, want %v", got, want)
		}
	}
}
