package leetcode

import "testing"

func TestLC2043Examples(t *testing.T) {
	state := Constructor2043([]int64{10, 100, 20, 50, 30})
	{
		got := state.Withdraw(3, 10)
		var want bool = true
		if got != want {
			t.Fatalf("step 2 (withdraw): got %v, want %v", got, want)
		}
	}
	{
		got := state.Transfer(5, 1, 20)
		var want bool = true
		if got != want {
			t.Fatalf("step 3 (transfer): got %v, want %v", got, want)
		}
	}
	{
		got := state.Deposit(5, 20)
		var want bool = true
		if got != want {
			t.Fatalf("step 4 (deposit): got %v, want %v", got, want)
		}
	}
	{
		got := state.Transfer(3, 4, 15)
		var want bool = false
		if got != want {
			t.Fatalf("step 5 (transfer): got %v, want %v", got, want)
		}
	}
	{
		got := state.Withdraw(10, 50)
		var want bool = false
		if got != want {
			t.Fatalf("step 6 (withdraw): got %v, want %v", got, want)
		}
	}
}
