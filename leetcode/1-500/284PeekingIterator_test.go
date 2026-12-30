package leetcode

import "testing"

type sliceIterator284 struct {
	values []int
}

func (iter *sliceIterator284) hasNext() bool {
	return len(iter.values) > 0
}

func (iter *sliceIterator284) next() int {
	value := iter.values[0]
	iter.values = iter.values[1:]
	return value
}

func TestPeekingIterator(t *testing.T) {
	iterator := Constructor284(&sliceIterator284{values: []int{1, 1000}})
	if !iterator.hasNext() || iterator.peek() != 1 || iterator.peek() != 1 || iterator.next() != 1 {
		t.Fatal("peek should be repeatable and next should consume the cached value")
	}
	if iterator.peek() != 1000 || !iterator.hasNext() || iterator.next() != 1000 || iterator.hasNext() {
		t.Fatal("the cached final value should be available until consumed")
	}
}
