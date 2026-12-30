package leetcode

import (
	"testing"
)

func TestLC2186Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    string
		want int
	}{
		{
			s:    "leetcode",
			t:    "coats",
			want: 7,
		},
		{
			s:    "night",
			t:    "thing",
			want: 0,
		},
	}
	for i, test := range tests {
		got := minSteps2186(test.s, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
