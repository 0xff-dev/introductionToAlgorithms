package leetcode

import (
	"testing"
)

func TestLC2904Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "100011001",
			k:    3,
			want: "11001",
		},
		{
			s:    "1011",
			k:    2,
			want: "11",
		},
		{
			s:    "000",
			k:    1,
			want: "",
		},
	}
	for i, test := range tests {
		got := shortestBeautifulSubstring(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
