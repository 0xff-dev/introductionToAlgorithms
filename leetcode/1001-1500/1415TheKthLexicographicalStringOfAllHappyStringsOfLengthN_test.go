package leetcode

import (
	"testing"
)

func TestLC1415Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want string
	}{
		{
			n:    1,
			k:    3,
			want: "c",
		},
		{
			n:    1,
			k:    4,
			want: "",
		},
		{
			n:    3,
			k:    9,
			want: "cab",
		},
	}
	for i, test := range tests {
		got := getHappyString(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
