package leetcode

import (
	"testing"
)

func TestLC1513Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "0110111",
			want: 9,
		},
		{
			s:    "101",
			want: 2,
		},
		{
			s:    "111111",
			want: 21,
		},
	}
	for i, test := range tests {
		got := numSub(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
