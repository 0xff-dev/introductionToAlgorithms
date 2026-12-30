package leetcode

import (
	"testing"
)

func TestLC3003Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "accca",
			k:    2,
			want: 3,
		},
		{
			s:    "aabaab",
			k:    3,
			want: 1,
		},
		{
			s:    "xxyz",
			k:    1,
			want: 4,
		},
	}
	for i, test := range tests {
		got := maxPartitionsAfterOperations(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
