package leetcode

import (
	"testing"
)

func TestLC1807Examples(t *testing.T) {
	tests := []struct {
		s         string
		knowledge [][]string
		want      string
	}{
		{
			s:         "(name)is(age)yearsold",
			knowledge: [][]string{{"name", "bob"}, {"age", "two"}},
			want:      "bobistwoyearsold",
		},
		{
			s:         "hi(name)",
			knowledge: [][]string{{"a", "b"}},
			want:      "hi?",
		},
		{
			s:         "(a)(a)(a)aaa",
			knowledge: [][]string{{"a", "yes"}},
			want:      "yesyesyesaaa",
		},
	}
	for i, test := range tests {
		got := evaluate(test.s, test.knowledge)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
