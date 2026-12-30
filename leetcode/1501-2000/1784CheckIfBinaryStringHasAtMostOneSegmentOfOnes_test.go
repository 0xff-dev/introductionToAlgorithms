package leetcode

import (
	"testing"
)

func TestLC1784Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "1001",
			want: false,
		},
		{
			s:    "110",
			want: true,
		},
	}
	for i, test := range tests {
		got := checkOnesSegment(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
