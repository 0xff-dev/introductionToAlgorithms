package leetcode

import (
	"testing"
)

func TestLC3343Examples(t *testing.T) {
	tests := []struct {
		num  string
		want int
	}{
		{
			num:  "123",
			want: 2,
		},
		{
			num:  "112",
			want: 1,
		},
		{
			num:  "12345",
			want: 0,
		},
	}
	for i, test := range tests {
		got := countBalancedPermutations(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
