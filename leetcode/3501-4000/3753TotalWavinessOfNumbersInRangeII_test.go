package leetcode

import (
	"testing"
)

func TestLC3753Examples(t *testing.T) {
	tests := []struct {
		num1 int64
		num2 int64
		want int64
	}{
		{
			num1: 120,
			num2: 130,
			want: 3,
		},
		{
			num1: 198,
			num2: 202,
			want: 3,
		},
		{
			num1: 4848,
			num2: 4848,
			want: 2,
		},
	}
	for i, test := range tests {
		got := totalWaviness3752(test.num1, test.num2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
