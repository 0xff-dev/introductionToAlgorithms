package leetcode

import (
	"testing"
)

func TestLC955Examples(t *testing.T) {
	tests := []struct {
		strs []string
		want int
	}{
		{
			strs: []string{"ca", "bb", "ac"},
			want: 1,
		},
		{
			strs: []string{"xc", "yb", "za"},
			want: 0,
		},
		{
			strs: []string{"zyx", "wvu", "tsr"},
			want: 3,
		},
	}
	for i, test := range tests {
		got := minDeletionSize955(test.strs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
