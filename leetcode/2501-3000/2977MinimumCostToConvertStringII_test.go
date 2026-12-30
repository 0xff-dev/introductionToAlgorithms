package leetcode

import (
	"testing"
)

func TestLC2977Examples(t *testing.T) {
	tests := []struct {
		source   string
		target   string
		original []string
		changed  []string
		cost     []int
		want     int64
	}{
		{
			source:   "abcd",
			target:   "acbe",
			original: []string{"a", "b", "c", "c", "e", "d"},
			changed:  []string{"b", "c", "b", "e", "b", "e"},
			cost:     []int{2, 5, 5, 1, 2, 20},
			want:     28,
		},
		{
			source:   "abcdefgh",
			target:   "acdeeghh",
			original: []string{"bcd", "fgh", "thh"},
			changed:  []string{"cde", "thh", "ghh"},
			cost:     []int{1, 3, 5},
			want:     9,
		},
		{
			source:   "abcdefgh",
			target:   "addddddd",
			original: []string{"bcd", "defgh"},
			changed:  []string{"ddd", "ddddd"},
			cost:     []int{100, 1578},
			want:     -1,
		},
	}
	for i, test := range tests {
		got := minimumCost2977(test.source, test.target, test.original, test.changed, test.cost)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
