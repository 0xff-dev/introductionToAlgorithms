package leetcode

import (
	"slices"
	"testing"
)

func TestLC2069Examples(t *testing.T) {
	state := Constructor2069(6, 3)
	state.Step(2)
	state.Step(2)
	{
		got := state.GetPos()
		var want []int = []int{4, 0}
		if !slices.Equal(got, want) {
			t.Fatalf("step 4 (getPos): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetDir()
		var want string = "East"
		if got != want {
			t.Fatalf("step 5 (getDir): got %v, want %v", got, want)
		}
	}
	state.Step(2)
	state.Step(1)
	state.Step(4)
	{
		got := state.GetPos()
		var want []int = []int{1, 2}
		if !slices.Equal(got, want) {
			t.Fatalf("step 9 (getPos): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetDir()
		var want string = "West"
		if got != want {
			t.Fatalf("step 10 (getDir): got %v, want %v", got, want)
		}
	}
}
