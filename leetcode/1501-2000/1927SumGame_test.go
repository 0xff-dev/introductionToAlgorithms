package leetcode

import (
	"testing"
)

func TestLC1927Examples(t *testing.T) {
	tests := []struct {
		num  string
		want bool
	}{
		{
			num:  "5023",
			want: false,
		},
		{
			num:  "25??",
			want: true,
		},
		{
			num:  "?3295???",
			want: false,
		},
	}
	for i, test := range tests {
		got := sumGame(test.num)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
