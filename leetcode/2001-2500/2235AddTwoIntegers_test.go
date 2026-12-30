package leetcode

import (
	"testing"
)

func TestLC2235Examples(t *testing.T) {
	tests := []struct {
		num1 int
		num2 int
		want int
	}{
		{
			num1: 12,
			num2: 5,
			want: 17,
		},
		{
			num1: -10,
			num2: 4,
			want: -6,
		},
	}
	for i, test := range tests {
		got := sum2235(test.num1, test.num2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
