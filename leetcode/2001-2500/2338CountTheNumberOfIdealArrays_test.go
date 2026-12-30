package leetcode

import (
	"testing"
)

func TestLC2338Examples(t *testing.T) {
	tests := []struct {
		n        int
		maxValue int
		want     int
	}{
		{
			n:        2,
			maxValue: 5,
			want:     10,
		},
		{
			n:        5,
			maxValue: 3,
			want:     11,
		},
	}
	for i, test := range tests {
		got := idealArrays(test.n, test.maxValue)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
