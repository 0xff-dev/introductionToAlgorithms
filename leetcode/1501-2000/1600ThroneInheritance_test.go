package leetcode

import (
	"slices"
	"testing"
)

func TestLC1600Examples(t *testing.T) {
	state := Constructor1600("king")
	state.Birth("king", "andy")
	state.Birth("king", "bob")
	state.Birth("king", "catherine")
	state.Birth("andy", "matthew")
	state.Birth("bob", "alex")
	state.Birth("bob", "asha")
	{
		got := state.GetInheritanceOrder()
		var want []string = []string{"king", "andy", "matthew", "bob", "alex", "asha", "catherine"}
		if !slices.Equal(got, want) {
			t.Fatalf("step 8 (getInheritanceOrder): got %v, want %v", got, want)
		}
	}
	state.Death("bob")
	{
		got := state.GetInheritanceOrder()
		var want []string = []string{"king", "andy", "matthew", "alex", "asha", "catherine"}
		if !slices.Equal(got, want) {
			t.Fatalf("step 10 (getInheritanceOrder): got %v, want %v", got, want)
		}
	}
}
