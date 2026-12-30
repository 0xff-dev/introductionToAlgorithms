package leetcode

import (
	"testing"
)

func TestLC3913Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "leetcode",
			want: "leetcedo",
		},
		{
			s:    "aeiaaioooa",
			want: "aaaaoooiie",
		},
		{
			s:    "baeiou",
			want: "baeiou",
		},
	}
	for i, test := range tests {
		got := sortVowels3913(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
