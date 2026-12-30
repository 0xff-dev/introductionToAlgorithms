package leetcode

import "testing"

func TestLC3885Examples(t *testing.T) {
	t.Run("example 1", func(t *testing.T) {
		state := Constructor3885([][]int{{5, 7}, {2, 7}, {9, 4}})
		{
			got := state.PollHighest()
			var want int = 2
			if got != want {
				t.Fatalf("step 2 (pollHighest): got %v, want %v", got, want)
			}
		}
		state.UpdatePriority(9, 7)
		{
			got := state.PollHighest()
			var want int = 5
			if got != want {
				t.Fatalf("step 4 (pollHighest): got %v, want %v", got, want)
			}
		}
		{
			got := state.PollHighest()
			var want int = 9
			if got != want {
				t.Fatalf("step 5 (pollHighest): got %v, want %v", got, want)
			}
		}
	})
	t.Run("example 2", func(t *testing.T) {
		state := Constructor3885([][]int{{4, 1}, {7, 2}})
		{
			got := state.PollHighest()
			var want int = 7
			if got != want {
				t.Fatalf("step 2 (pollHighest): got %v, want %v", got, want)
			}
		}
		{
			got := state.PollHighest()
			var want int = 4
			if got != want {
				t.Fatalf("step 3 (pollHighest): got %v, want %v", got, want)
			}
		}
		{
			got := state.PollHighest()
			var want int = -1
			if got != want {
				t.Fatalf("step 4 (pollHighest): got %v, want %v", got, want)
			}
		}
	})
}
