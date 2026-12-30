package leetcode

import (
	"slices"
	"testing"
)

func TestLC2241Examples(t *testing.T) {
	state := Constructor2241()
	state.Deposit([]int{0, 0, 1, 2, 1})
	{
		got := state.Withdraw(600)
		var want []int = []int{0, 0, 1, 0, 1}
		if !slices.Equal(got, want) {
			t.Fatalf("step 3 (withdraw): got %v, want %v", got, want)
		}
	}
	state.Deposit([]int{0, 1, 0, 1, 1})
	{
		got := state.Withdraw(600)
		var want []int = []int{-1}
		if !slices.Equal(got, want) {
			t.Fatalf("step 5 (withdraw): got %v, want %v", got, want)
		}
	}
	{
		got := state.Withdraw(550)
		var want []int = []int{0, 1, 0, 0, 1}
		if !slices.Equal(got, want) {
			t.Fatalf("step 6 (withdraw): got %v, want %v", got, want)
		}
	}
}
