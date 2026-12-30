package leetcode

import (
	"testing"
)

func TestLC2429Examples(t *testing.T) {
	tests := []struct {
		num1 int
		num2 int
		want int
	}{
		{
			num1: 3,
			num2: 5,
			want: 3,
		},
		{
			num1: 1,
			num2: 12,
			want: 3,
		},
	}
	for i, test := range tests {
		got := minimizeXor(test.num1, test.num2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
