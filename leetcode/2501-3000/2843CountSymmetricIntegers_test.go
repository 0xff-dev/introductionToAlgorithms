package leetcode

import (
	"testing"
)

func TestLC2843Examples(t *testing.T) {
	tests := []struct {
		low  int
		high int
		want int
	}{
		{
			low:  1,
			high: 100,
			want: 9,
		},
		{
			low:  1200,
			high: 1230,
			want: 4,
		},
	}
	for i, test := range tests {
		got := countSymmetricIntegers(test.low, test.high)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
