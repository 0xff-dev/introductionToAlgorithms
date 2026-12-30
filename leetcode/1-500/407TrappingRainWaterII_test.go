package leetcode

import "testing"

func TestTrapRainWater(t *testing.T) {
	if got := trapRainWater([][]int{{1, 4, 3, 1, 3, 2}, {3, 2, 1, 3, 2, 4}, {2, 3, 3, 2, 3, 1}}); got != 4 {
		t.Errorf("trapRainWater([][]int{{1, 4, 3, 1, 3, 2}, {3, 2, 1, 3, 2, 4}, {2, 3, 3, 2, 3, 1}}) = %v, want %v", got, 4)
	}
	if got := trapRainWater([][]int{{2, 2}, {2, 2}}); got != 0 {
		t.Errorf("trapRainWater([][]int{{2, 2}, {2, 2}}) = %v, want %v", got, 0)
	}
}
