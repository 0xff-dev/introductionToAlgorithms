package leetcode

import "testing"

func TestLC641Examples(t *testing.T) {
	state := Constructor641(3)
	{
		got := state.InsertLast(1)
		var want bool = true
		if got != want {
			t.Fatalf("step 2 (insertLast): got %v, want %v", got, want)
		}
	}
	{
		got := state.InsertLast(2)
		var want bool = true
		if got != want {
			t.Fatalf("step 3 (insertLast): got %v, want %v", got, want)
		}
	}
	{
		got := state.InsertFront(3)
		var want bool = true
		if got != want {
			t.Fatalf("step 4 (insertFront): got %v, want %v", got, want)
		}
	}
	{
		got := state.InsertFront(4)
		var want bool = false
		if got != want {
			t.Fatalf("step 5 (insertFront): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetRear()
		var want int = 2
		if got != want {
			t.Fatalf("step 6 (getRear): got %v, want %v", got, want)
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
		got := state.DeleteLast()
		var want bool = true
		if got != want {
			t.Fatalf("step 8 (deleteLast): got %v, want %v", got, want)
		}
	}
	{
		got := state.InsertFront(4)
		var want bool = true
		if got != want {
			t.Fatalf("step 9 (insertFront): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetFront()
		var want int = 4
		if got != want {
			t.Fatalf("step 10 (getFront): got %v, want %v", got, want)
		}
	}
}
