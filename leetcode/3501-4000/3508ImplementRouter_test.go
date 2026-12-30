package leetcode

import (
	"slices"
	"testing"
)

func TestLC3508Examples(t *testing.T) {
	t.Run("example 1", func(t *testing.T) {
		state := Constructor3504(3)
		{
			got := state.AddPacket(1, 4, 90)
			var want bool = true
			if got != want {
				t.Fatalf("step 2 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.AddPacket(2, 5, 90)
			var want bool = true
			if got != want {
				t.Fatalf("step 3 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.AddPacket(1, 4, 90)
			var want bool = false
			if got != want {
				t.Fatalf("step 4 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.AddPacket(3, 5, 95)
			var want bool = true
			if got != want {
				t.Fatalf("step 5 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.AddPacket(4, 5, 105)
			var want bool = true
			if got != want {
				t.Fatalf("step 6 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.ForwardPacket()
			var want []int = []int{2, 5, 90}
			if !slices.Equal(got, want) {
				t.Fatalf("step 7 (forwardPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.AddPacket(5, 2, 110)
			var want bool = true
			if got != want {
				t.Fatalf("step 8 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.GetCount(5, 100, 110)
			var want int = 1
			if got != want {
				t.Fatalf("step 9 (getCount): got %v, want %v", got, want)
			}
		}
	})
	t.Run("example 2", func(t *testing.T) {
		state := Constructor3504(2)
		{
			got := state.AddPacket(7, 4, 90)
			var want bool = true
			if got != want {
				t.Fatalf("step 2 (addPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.ForwardPacket()
			var want []int = []int{7, 4, 90}
			if !slices.Equal(got, want) {
				t.Fatalf("step 3 (forwardPacket): got %v, want %v", got, want)
			}
		}
		{
			got := state.ForwardPacket()
			var want []int = []int{}
			if !slices.Equal(got, want) {
				t.Fatalf("step 4 (forwardPacket): got %v, want %v", got, want)
			}
		}
	})
}
