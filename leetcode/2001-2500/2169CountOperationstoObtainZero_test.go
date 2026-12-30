package leetcode

import (
	"testing"
)

func TestLC2169Examples(t *testing.T) {
	tests := []struct {
		num1 int
		num2 int
		want int
	}{
		{
			num1: 2,
			num2: 3,
			want: 3,
		},
		{
			num1: 10,
			num2: 10,
			want: 1,
		},
	}
	for i, test := range tests {
		got := countOperations(test.num1, test.num2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
