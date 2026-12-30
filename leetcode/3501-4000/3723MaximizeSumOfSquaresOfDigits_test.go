package leetcode

import (
	"testing"
)

func TestLC3723Examples(t *testing.T) {
	tests := []struct {
		num  int
		sum  int
		want string
	}{
		{
			num:  2,
			sum:  3,
			want: "30",
		},
		{
			num:  2,
			sum:  17,
			want: "98",
		},
		{
			num:  1,
			sum:  10,
			want: "",
		},
	}
	for i, test := range tests {
		got := maxSumOfSquares(test.num, test.sum)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
