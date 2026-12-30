package datastructure

type queue struct {
	nodes []*treeNode
}

func NewQueue() *queue {
	return &queue{}
}

func (q *queue) Enqueue(node *treeNode) {
	q.nodes = append(q.nodes, node)
}

func (q *queue) Empty() bool {
	return len(q.nodes) == 0
}

func (q *queue) Peek() *treeNode {
	if q.Empty() {
		return nil
	}
	return q.nodes[0]
}

func (q *queue) Dequeue() *treeNode {
	if q.Empty() {
		return nil
	}
	front := q.nodes[0]
	q.nodes[0] = nil
	q.nodes = q.nodes[1:]
	return front
}
