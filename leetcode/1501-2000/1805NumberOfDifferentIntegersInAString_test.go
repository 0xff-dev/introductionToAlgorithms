package leetcode

import "testing"

func TestLC1805Examples(t *testing.T) {
	for i, test := range []struct {
		word string
		want int
	}{
		{
			word: "a 123 bc 34 d 8 ef 34 ",
			want: 3,
		},
		{
			word: "leet 1234 code 234 ",
			want: 2,
		},
		{
			word: "a 1 b 01 c 001 ",
			want: 1,
		},
	} {
		got := numDifferentIntegers(test.word)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
