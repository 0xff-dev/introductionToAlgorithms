package leetcode

import (
	"testing"
)

func TestLC3483Examples(t *testing.T) {
	tests := []struct {
		digits []int
		want   int
	}{
		{
			digits: []int{1, 2, 3, 4},
			want:   12,
		},
		{
			digits: []int{0, 2, 2},
			want:   2,
		},
		{
			digits: []int{6, 6, 6},
			want:   1,
		},
		{
			digits: []int{1, 3, 5},
			want:   0,
		},
	}
	for i, test := range tests {
		got := totalNumbers(test.digits)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
