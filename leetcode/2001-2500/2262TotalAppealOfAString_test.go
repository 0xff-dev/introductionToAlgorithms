package leetcode

import (
	"testing"
)

func TestLC2262Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int64
	}{
		{
			s:    "abbca",
			want: 28,
		},
		{
			s:    "code",
			want: 20,
		},
	}
	for i, test := range tests {
		got := appealSum(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
