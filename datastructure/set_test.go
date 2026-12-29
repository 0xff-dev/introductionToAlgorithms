package datastructure

import "testing"

func TestSetIsSuperSet(t *testing.T) {
	larger := Set{"a": {}, "b": {}}
	smaller := Set{"a": {}}
	if !larger.IsSuperSet(smaller) || smaller.IsSuperSet(larger) ||
		!larger.IsSuperSet(larger) || !larger.IsSuperSet(nil) {
		t.Fatal("IsSuperSet disagrees with set inclusion")
	}
}
