package leetcode

import (
	"slices"
	"testing"
)

func TestNestedIterator(t *testing.T) {
	var one, negative, zero, empty, nested NestedInteger
	one.SetInteger(1)
	negative.SetInteger(-2)
	zero.SetInteger(0)
	nested.Add(empty)
	nested.Add(negative)
	nested.Add(zero)

	iterator := Constructor3([]*NestedInteger{&one, &nested, &empty})
	var got []int
	for iterator.HasNext() {
		got = append(got, iterator.Next())
	}
	if want := []int{1, -2, 0}; !slices.Equal(got, want) {
		t.Fatalf("flattened values = %v, want %v", got, want)
	}
	if Constructor3([]*NestedInteger{&empty}).HasNext() {
		t.Fatal("an empty list should have no next value")
	}
}
