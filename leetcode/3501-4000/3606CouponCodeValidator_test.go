package leetcode

import (
	"slices"
	"testing"
)

func TestLC3606Examples(t *testing.T) {
	tests := []struct {
		code         []string
		businessLine []string
		isActive     []bool
		want         []string
	}{
		{
			code:         []string{"SAVE20", "", "PHARMA5", "SAVE@20"},
			businessLine: []string{"restaurant", "grocery", "pharmacy", "restaurant"},
			isActive:     []bool{true, true, true, true},
			want:         []string{"PHARMA5", "SAVE20"},
		},
		{
			code:         []string{"GROCERY15", "ELECTRONICS_50", "DISCOUNT10"},
			businessLine: []string{"grocery", "electronics", "invalid"},
			isActive:     []bool{false, true, true},
			want:         []string{"ELECTRONICS_50"},
		},
	}
	for i, test := range tests {
		got := validateCoupons(test.code, test.businessLine, test.isActive)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
