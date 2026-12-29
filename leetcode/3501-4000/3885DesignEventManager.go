package leetcode

import "container/heap"

type event3885 struct {
	eventID int
	prio    int
	index   int
}

type eventList []*event3885

func (l *eventList) Len() int {
	return len(*l)
}

func (l *eventList) Less(i, j int) bool {
	a, b := (*l)[i], (*l)[j]
	if a.prio == b.prio {
		return a.eventID < b.eventID
	}
	return a.prio > b.prio
}

func (l *eventList) Swap(i, j int) {
	(*l)[i], (*l)[j] = (*l)[j], (*l)[i]
	(*l)[i].index = i
	(*l)[j].index = j
}

func (l *eventList) Push(x any) {
	e := x.(*event3885)
	e.index = len(*l)
	*l = append(*l, e)
}

func (l *eventList) Pop() any {
	old := *l
	n := len(old)
	x := old[n-1]
	*l = old[:n-1]
	return x
}

type EventManager struct {
	cache map[int]*event3885
	list  *eventList
}

func Constructor3885(events [][]int) EventManager {
	e := EventManager{
		cache: make(map[int]*event3885),
		list:  new(eventList),
	}

	for _, event := range events {
		e3 := &event3885{
			eventID: event[0],
			prio:    event[1],
		}
		e.cache[event[0]] = e3
		heap.Push(e.list, e3)
	}
	return e
}

func (this *EventManager) UpdatePriority(eventId int, newPriority int) {
	e, ok := this.cache[eventId]
	if !ok {
		return
	}

	e.prio = newPriority
	heap.Fix(this.list, e.index)
}

func (this *EventManager) PollHighest() int {
	if this.list.Len() == 0 {
		return -1
	}

	top := heap.Pop(this.list).(*event3885)
	return top.eventID
}
