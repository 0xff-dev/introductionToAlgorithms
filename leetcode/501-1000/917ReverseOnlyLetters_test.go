package leetcode

import (
	"testing"
)

func TestLC917Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "ab-cd",
			want: "dc-ba",
		},
		{
			s:    "a-bC-dEf-ghIj",
			want: "j-Ih-gfE-dCba",
		},
		{
			s:    "Test1ng-Leet=code-Q!",
			want: "Qedo1ct-eeLg=ntse-T!",
		},
	}
	for i, test := range tests {
		got := reverseOnlyLetters(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
