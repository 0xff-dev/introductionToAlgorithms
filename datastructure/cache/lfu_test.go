package cache

import (
	"testing"
	"time"
)

func TestLFUList(t *testing.T) {
	list := NewLFUList()
	list.size = 2
	first := &lfuNode{Val: 1, Fre: 1, AddTime: time.Unix(0, 0)}
	second := &lfuNode{Val: 2, Fre: 1, AddTime: time.Unix(1, 0)}
	third := &lfuNode{Val: 3, Fre: 1, AddTime: time.Unix(2, 0)}
	list.Add(second)
	list.Add(first)
	if list.header != first || list.tail != second || list.length != 2 {
		t.Fatal("equal-frequency items are out of order")
	}
	list.Add(third)
	if list.Find(1) != nil || list.length != 2 {
		t.Fatal("the oldest item at the lowest frequency should be evicted")
	}
	if got := list.Get(2); got != second || list.tail != second || second.Fre != 2 {
		t.Fatal("Get should keep the node identity and move it up in frequency")
	}
	list.Set(2, 4)
	if list.Find(2) != nil || list.Find(4) != second || second.Fre != 3 {
		t.Fatal("Set should update the existing node")
	}
	list.Delete(second)
	list.Delete(third)
	list.Delete(third)
	if list.header != nil || list.tail != nil || list.length != 0 {
		t.Fatal("deleting all elements should reset the list")
	}
}
