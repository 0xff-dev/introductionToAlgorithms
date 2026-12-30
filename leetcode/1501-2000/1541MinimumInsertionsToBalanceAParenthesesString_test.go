package leetcode

import (
	"testing"
)

func TestLC1541Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "(()))",
			want: 1,
		},
		{
			s:    "())",
			want: 0,
		},
		{
			s:    "))())(",
			want: 3,
		},
	}
	for i, test := range tests {
		got := minInsertions1541(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
