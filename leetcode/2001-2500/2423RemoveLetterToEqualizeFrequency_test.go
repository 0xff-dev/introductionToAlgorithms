package leetcode

import (
	"testing"
)

func TestLC2423Examples(t *testing.T) {
	tests := []struct {
		word string
		want bool
	}{
		{
			word: "abcc",
			want: true,
		},
		{
			word: "aazz",
			want: false,
		},
	}
	for i, test := range tests {
		got := equalFrequency(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
