package leetcode

import (
	"testing"
)

func TestLC3474Examples(t *testing.T) {
	tests := []struct {
		str1 string
		str2 string
		want string
	}{
		{
			str1: "TFTF",
			str2: "ab",
			want: "ababa",
		},
		{
			str1: "TFTF",
			str2: "abc",
			want: "",
		},
		{
			str1: "F",
			str2: "d",
			want: "a",
		},
	}
	for i, test := range tests {
		got := generateString(test.str1, test.str2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
