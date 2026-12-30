package leetcode

import (
	"testing"
)

func TestLC866Examples(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{
			n:    6,
			want: 7,
		},
		{
			n:    8,
			want: 11,
		},
		{
			n:    13,
			want: 101,
		},
	}
	for i, test := range tests {
		got := primePalindrome(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
