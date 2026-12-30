package leetcode

import (
	"testing"
)

func TestLC1320Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "CAKE",
			want: 3,
		},
		{
			word: "HAPPY",
			want: 6,
		},
	}
	for i, test := range tests {
		got := minimumDistance1320(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
