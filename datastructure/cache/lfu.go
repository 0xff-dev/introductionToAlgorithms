package cache

import (
	"fmt"
	"time"
)

type lfuNode struct {
	Fre     int
	Val     int
	AddTime time.Time
	Next    *lfuNode
}

func (node *lfuNode) Less(other *lfuNode) bool {
	if node.Fre == other.Fre {
		return node.AddTime.Before(other.AddTime)
	}
	return node.Fre < other.Fre
}

// lfuList keeps the least frequent item first. Ties favor the older item for
// eviction. Lookups and sorted insertion take linear time.
type lfuList struct {
	header, tail *lfuNode
	size         int
	length       int
}

func NewLFUList() *lfuList {
	return &lfuList{size: 5}
}

func (l *lfuList) Add(node *lfuNode) {
	if node == nil || l.size <= 0 {
		return
	}
	l.Delete(node)
	if l.length == l.size {
		l.Delete(l.header)
	}
	l.insert(node)
}

func (l *lfuList) insert(node *lfuNode) {
	link := &l.header
	for *link != nil && !node.Less(*link) {
		link = &(*link).Next
	}
	node.Next = *link
	*link = node
	if node.Next == nil {
		l.tail = node
	}
	l.length++
}

func (l *lfuList) Delete(node *lfuNode) {
	if node == nil {
		return
	}
	var previous *lfuNode
	link := &l.header
	for *link != nil {
		if *link == node {
			*link = node.Next
			if l.tail == node {
				l.tail = previous
			}
			node.Next = nil
			l.length--
			return
		}
		previous = *link
		link = &previous.Next
	}
}

func (l *lfuList) Find(key int) *lfuNode {
	for node := l.header; node != nil; node = node.Next {
		if node.Val == key {
			return node
		}
	}
	return nil
}

func (l *lfuList) Dis() {
	for node := l.header; node != nil; node = node.Next {
		fmt.Printf("Fre: %d, Val: %d, Time: %s\n", node.Fre, node.Val, node.AddTime)
	}
}

func (l *lfuList) Sort() {
	node := l.header
	l.header, l.tail, l.length = nil, nil, 0
	for node != nil {
		next := node.Next
		l.insert(node)
		node = next
	}
}

func (l *lfuList) Get(key int) *lfuNode {
	node := l.Find(key)
	if node == nil {
		return nil
	}
	l.Delete(node)
	node.Fre++
	l.insert(node)
	return node
}

func (l *lfuList) Set(key, newKey int) {
	node := l.Find(key)
	if node == nil {
		l.Add(&lfuNode{Fre: 1, Val: newKey, AddTime: time.Now()})
		return
	}
	l.Delete(node)
	node.Fre++
	node.Val = newKey
	l.insert(node)
}
