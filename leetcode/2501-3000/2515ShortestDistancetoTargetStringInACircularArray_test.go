package leetcode

import (
	"testing"
)

func TestLC2515Examples(t *testing.T) {
	tests := []struct {
		words      []string
		target     string
		startIndex int
		want       int
	}{
		{
			words:      []string{"hello", "i", "am", "leetcode", "hello"},
			target:     "hello",
			startIndex: 1,
			want:       1,
		},
		{
			words:      []string{"a", "b", "leetcode"},
			target:     "leetcode",
			startIndex: 0,
			want:       1,
		},
		{
			words:      []string{"i", "eat", "leetcode"},
			target:     "ate",
			startIndex: 0,
			want:       -1,
		},
	}
	for i, test := range tests {
		got := closestTarget(test.words, test.target, test.startIndex)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
