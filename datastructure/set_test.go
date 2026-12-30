package datastructure

import "testing"

func TestSetIsSuperset(t *testing.T) {
	larger := Set{"a": {}, "b": {}}
	smaller := Set{"a": {}}
	if !larger.IsSuperset(smaller) || smaller.IsSuperset(larger) ||
		!larger.IsSuperset(larger) || !larger.IsSuperset(nil) {
		t.Fatal("IsSuperset disagrees with set inclusion")
	}
}
