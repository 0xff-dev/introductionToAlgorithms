package leetcode

import (
	"testing"
)

func TestLC1945Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "iiii",
			k:    1,
			want: 36,
		},
		{
			s:    "leetcode",
			k:    2,
			want: 6,
		},
		{
			s:    "zbax",
			k:    2,
			want: 8,
		},
	}
	for i, test := range tests {
		got := getLucky(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
