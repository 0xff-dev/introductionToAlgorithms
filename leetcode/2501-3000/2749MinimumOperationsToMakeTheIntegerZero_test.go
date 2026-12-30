package leetcode

import (
	"testing"
)

func TestLC2749Examples(t *testing.T) {
	tests := []struct {
		num1 int
		num2 int
		want int
	}{
		{
			num1: 3,
			num2: -2,
			want: 3,
		},
		{
			num1: 5,
			num2: 7,
			want: -1,
		},
	}
	for i, test := range tests {
		got := makeTheIntegerZero(test.num1, test.num2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
