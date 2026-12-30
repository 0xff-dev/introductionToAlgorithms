package leetcode

import (
	"testing"
)

func TestLC1624Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "aa",
			want: 0,
		},
		{
			s:    "abca",
			want: 2,
		},
		{
			s:    "cbzxy",
			want: -1,
		},
	}
	for i, test := range tests {
		got := maxLengthBetweenEqualCharacters(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
