package leetcode

import (
	"testing"
)

func TestLC3335Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    int
		want int
	}{
		{
			s:    "abcyy",
			t:    2,
			want: 7,
		},
		{
			s:    "azbk",
			t:    1,
			want: 5,
		},
	}
	for i, test := range tests {
		got := lengthAfterTransformations3335(test.s, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
