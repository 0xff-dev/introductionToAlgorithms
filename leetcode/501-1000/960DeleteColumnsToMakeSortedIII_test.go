package leetcode

import (
	"testing"
)

func TestLC960Examples(t *testing.T) {
	tests := []struct {
		A    []string
		want int
	}{
		{
			A:    []string{"babca", "bbazb"},
			want: 3,
		},
		{
			A:    []string{"edcba"},
			want: 4,
		},
		{
			A:    []string{"ghi", "def", "abc"},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minDeletionSize960(test.A)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
