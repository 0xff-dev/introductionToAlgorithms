package leetcode

import "testing"

func TestCanMeasureWater(t *testing.T) {
	if got := canMeasureWater(3, 5, 4); got != true {
		t.Errorf("canMeasureWater(3, 5, 4) = %v, want %v", got, true)
	}
	if got := canMeasureWater(2, 6, 5); got != false {
		t.Errorf("canMeasureWater(2, 6, 5) = %v, want %v", got, false)
	}
	if got := canMeasureWater(1, 2, 3); got != true {
		t.Errorf("canMeasureWater(1, 2, 3) = %v, want %v", got, true)
	}
}
