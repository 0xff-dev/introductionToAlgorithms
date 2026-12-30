package leetcode

import "testing"

func TestMinMutation(t *testing.T) {
	if got := minMutation("AACCGGTT", "AACCGGTA", []string{"AACCGGTA"}); got != 1 {
		t.Errorf("minMutation(\"AACCGGTT\", \"AACCGGTA\", []string{\"AACCGGTA\"}) = %v, want %v", got, 1)
	}
	if got := minMutation("AACCGGTT", "AAACGGTA", []string{"AACCGGTA", "AACCGCTA", "AAACGGTA"}); got != 2 {
		t.Errorf("minMutation(\"AACCGGTT\", \"AAACGGTA\", []string{\"AACCGGTA\", \"AACCGCTA\", \"AAACGGTA\"}) = %v, want %v", got, 2)
	}
	if got := minMutation("AACCGGTT", "AACCGGTA", nil); got != -1 {
		t.Errorf("minMutation(\"AACCGGTT\", \"AACCGGTA\", nil) = %v, want %v", got, -1)
	}
}
