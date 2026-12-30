package leetcode

import "testing"

func TestArrangeCoins(t *testing.T) {
	if got := arrangeCoins(1); got != 1 {
		t.Errorf("arrangeCoins(1) = %v, want %v", got, 1)
	}
	if got := arrangeCoins(8); got != 3 {
		t.Errorf("arrangeCoins(8) = %v, want %v", got, 3)
	}
	if got := arrangeCoins(2147483647); got != 65535 {
		t.Errorf("arrangeCoins(2147483647) = %v, want %v", got, 65535)
	}
}
