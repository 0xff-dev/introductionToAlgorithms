package leetcode

import (
	"testing"
)

func TestLC1010Examples(t *testing.T) {
	tests := []struct {
		time []int
		want int
	}{
		{
			time: []int{30, 20, 150, 100, 40},
			want: 3,
		},
		{
			time: []int{60, 60, 60},
			want: 3,
		},
	}
	for i, test := range tests {
		got := numPairsDivisibleBy60(test.time)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
