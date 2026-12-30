package leetcode

import (
	"slices"
	"testing"
)

func TestLC1096Examples(t *testing.T) {
	tests := []struct {
		expression string
		want       []string
	}{
		{
			expression: "{a,b}{c,{d,e}}",
			want:       []string{"ac", "ad", "ae", "bc", "bd", "be"},
		},
		{
			expression: "{{a,z},a{b,c},{ab,z}}",
			want:       []string{"a", "ab", "ac", "z"},
		},
	}
	for i, test := range tests {
		got := braceExpansionII(test.expression)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
