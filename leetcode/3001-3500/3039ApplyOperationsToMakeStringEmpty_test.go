package leetcode

import (
	"testing"
)

func TestLC3039Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "aabcbbca",
			want: "ba",
		},
		{
			s:    "abcd",
			want: "abcd",
		},
	}
	for i, test := range tests {
		got := lastNonEmptyString(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
