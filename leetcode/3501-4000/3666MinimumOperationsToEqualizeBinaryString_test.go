package leetcode

import (
	"testing"
)

func TestLC3666Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "110",
			k:    1,
			want: 1,
		},
		{
			s:    "0101",
			k:    3,
			want: 2,
		},
		{
			s:    "101",
			k:    2,
			want: -1,
		},
	}
	for i, test := range tests {
		got := minOperations3666(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
