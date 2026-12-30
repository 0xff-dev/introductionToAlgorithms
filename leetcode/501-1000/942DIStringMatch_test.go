package leetcode

import "testing"

func TestDIStringMatch(t *testing.T) {
	for _, signs := range []string{"IDID", "III", "DDI", "D"} {
		got := diStringMatch(signs)
		if len(got) != len(signs)+1 {
			t.Fatalf("diStringMatch(%q) = %v, wrong length", signs, got)
		}
		seen := make([]bool, len(got))
		for _, value := range got {
			if value < 0 || value >= len(seen) || seen[value] {
				t.Fatalf("diStringMatch(%q) = %v, invalid permutation", signs, got)
			}
			seen[value] = true
		}
		for i, sign := range signs {
			if (sign == 'I' && got[i] >= got[i+1]) || (sign == 'D' && got[i] <= got[i+1]) {
				t.Fatalf("diStringMatch(%q) = %v, wrong comparison at index %d", signs, got, i)
			}
		}
	}
}
