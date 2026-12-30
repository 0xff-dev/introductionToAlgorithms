package datastructure

import (
	"fmt"
	"slices"
	"testing"
)

type testType struct {
	Int int
}

func (self *testType) Less(other interface{}) bool {
	otherObj, _ := other.(*testType)
	return self.Int < otherObj.Int
}

func (self *testType) Swap(other interface{}) {
	otherObj, _ := other.(*testType)
	self.Int, (*otherObj).Int = (*otherObj).Int, self.Int
}
func (self *testType) Print() {
	fmt.Println("test type: ", self.Int)
}

func TestList_Sort(t *testing.T) {
	for _, values := range [][]int{nil, {1}, {3, 1, 2, 0, 4}, {4, 0, 1, 3, 2}, {2, 2, 1, 3, 2}} {
		list := NewList()
		for _, value := range values {
			list.InsertTail(&testType{value})
		}
		list.Sort()
		want := slices.Clone(values)
		slices.Sort(want)
		if got := listValues(list); !slices.Equal(got, want) {
			t.Fatalf("sort %v = %v, want %v", values, got, want)
		}
		list.Reverse(true)
		slices.Reverse(want)
		if got := listValues(list); !slices.Equal(got, want) {
			t.Fatalf("recursive reverse = %v, want %v", got, want)
		}
		list.Reverse(false)
		slices.Reverse(want)
		if got := listValues(list); !slices.Equal(got, want) {
			t.Fatalf("iterative reverse = %v, want %v", got, want)
		}
	}
}

func listValues(list *List) []int {
	var values []int
	for node := list.Head; node != nil; node = node.next {
		values = append(values, node.data.(*testType).Int)
	}
	return values
}

func TestList_CycleNode(t *testing.T) {
	list := NewList()
	for in := 0; in < 6; in++ {
		list.InsertTail(&testType{in})
	}
	NewList().LinkTailTo(0)
	list.LinkTailTo(-1)
	list.LinkTailTo(6)
	if hasCycle, _ := list.HasCycle(); hasCycle {
		t.Fatal("invalid cycle index created a cycle")
	}
	list.LinkTailTo(5)
	list.LinkTailTo(3)
	if node := list.CycleEntry(); node == nil || node.data.(*testType).Int != 5 || node.next != node {
		t.Fatal("cycle should start at the tail and remain unchanged on a second call")
	}
}
