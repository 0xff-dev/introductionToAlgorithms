package leetcode

import "testing"

func TestCountSegments(t *testing.T) {
	if got := countSegments("Hello, my name is John"); got != 5 {
		t.Errorf("countSegments(\"Hello, my name is John\") = %v, want %v", got, 5)
	}
	if got := countSegments("  a  b "); got != 2 {
		t.Errorf("countSegments(\"  a  b \") = %v, want %v", got, 2)
	}
	if got := countSegments("  "); got != 0 {
		t.Errorf("countSegments(\"  \") = %v, want %v", got, 0)
	}
}
