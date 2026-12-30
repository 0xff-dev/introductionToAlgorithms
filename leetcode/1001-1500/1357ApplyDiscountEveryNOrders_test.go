package leetcode

import (
	"math"
	"testing"
)

func TestLC1357Examples(t *testing.T) {
	state := Constructor1357(3, 50, []int{1, 2, 3, 4, 5, 6, 7}, []int{100, 200, 300, 400, 300, 200, 100})
	{
		got := state.GetBill([]int{1, 2}, []int{1, 2})
		var want float64 = 500.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 2 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{3, 7}, []int{10, 10})
		var want float64 = 4000.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 3 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{1, 2, 3, 4, 5, 6, 7}, []int{1, 1, 1, 1, 1, 1, 1})
		var want float64 = 800.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 4 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{4}, []int{10})
		var want float64 = 4000.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 5 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{7, 3}, []int{10, 10})
		var want float64 = 4000.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 6 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{7, 5, 3, 1, 6, 4, 2}, []int{10, 10, 10, 9, 9, 9, 7})
		var want float64 = 7350.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 7 (getBill): got %v, want %v", got, want)
		}
	}
	{
		got := state.GetBill([]int{2, 3, 5}, []int{5, 3, 2})
		var want float64 = 2500.0
		if math.IsNaN(got) || math.Abs(got-want) > 1e-5 {
			t.Fatalf("step 8 (getBill): got %v, want %v", got, want)
		}
	}
}
