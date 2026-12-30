package leetcode

import "testing"

func TestDeserializeNestedInteger(t *testing.T) {
	integer := deserialize("-12")
	if integer == nil || !integer.IsInteger() || integer.GetInteger() != -12 {
		t.Fatal("a single signed integer should parse as a scalar")
	}
	list := deserialize("[123,[-4,[]],0]")
	if list == nil || list.IsInteger() {
		t.Fatal("an expression with brackets should parse as a list")
	}
	top := list.GetList()
	if len(top) != 3 || !top[0].IsInteger() || top[0].GetInteger() != 123 ||
		top[1].IsInteger() || !top[2].IsInteger() || top[2].GetInteger() != 0 {
		t.Fatalf("invalid top-level items: %v", top)
	}
	nested := top[1].GetList()
	if len(nested) != 2 || !nested[0].IsInteger() || nested[0].GetInteger() != -4 ||
		nested[1].IsInteger() || len(nested[1].GetList()) != 0 {
		t.Fatalf("invalid nested items: %v", nested)
	}
}
