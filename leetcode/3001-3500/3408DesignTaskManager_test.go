package leetcode

import "testing"

func TestLC3408Examples(t *testing.T) {
	state := Constructor3409([][]int{{1, 101, 10}, {2, 102, 20}, {3, 103, 15}})
	state.Add(4, 104, 5)
	state.Edit(102, 8)
	{
		got := state.ExecTop()
		var want int = 3
		if got != want {
			t.Fatalf("step 4 (execTop): got %v, want %v", got, want)
		}
	}
	state.Rmv(101)
	state.Add(5, 105, 15)
	{
		got := state.ExecTop()
		var want int = 5
		if got != want {
			t.Fatalf("step 7 (execTop): got %v, want %v", got, want)
		}
	}
}
