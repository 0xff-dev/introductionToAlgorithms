package leetcode

import (
	"testing"
)

func TestLC3016Examples(t *testing.T) {
	tests := []struct {
		word string
		want int
	}{
		{
			word: "abcde",
			want: 5,
		},
		{
			word: "xyzxyzxyzxyz",
			want: 12,
		},
		{
			word: "aabbccddeeffgghhiiiiii",
			want: 24,
		},
	}
	for i, test := range tests {
		got := minimumPushes(test.word)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
