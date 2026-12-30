package leetcode

import (
	"testing"
)

func TestLC3498Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abc",
			want: 148,
		},
		{
			s:    "zaza",
			want: 160,
		},
	}
	for i, test := range tests {
		got := reverseDegree(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
