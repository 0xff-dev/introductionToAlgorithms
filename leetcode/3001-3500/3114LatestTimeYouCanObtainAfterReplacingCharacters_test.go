package leetcode

import (
	"testing"
)

func TestLC3114Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "1?:?4",
			want: "11:54",
		},
		{
			s:    "0?:5?",
			want: "09:59",
		},
	}
	for i, test := range tests {
		got := findLatestTime(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
