package leetcode

type Iterator interface {
	hasNext() bool
	next() int
}

type PeekingIterator struct {
	iter      Iterator
	peeked    int
	hasPeeked bool
}

func Constructor284(iter Iterator) *PeekingIterator {
	return &PeekingIterator{iter: iter}
}

func (iter *PeekingIterator) hasNext() bool {
	return iter.hasPeeked || iter.iter.hasNext()
}

func (iter *PeekingIterator) next() int {
	if iter.hasPeeked {
		iter.hasPeeked = false
		return iter.peeked
	}
	return iter.iter.next()
}

func (iter *PeekingIterator) peek() int {
	if !iter.hasPeeked {
		iter.peeked = iter.iter.next()
		iter.hasPeeked = true
	}
	return iter.peeked
}
