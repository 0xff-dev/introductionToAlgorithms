package datastructure

import "errors"

var errEmptyStack = errors.New("empty stack")

type stack struct {
	nodes []*treeNode
}

func NewStack() *stack {
	return &stack{}
}

func (s *stack) Empty() bool {
	return len(s.nodes) == 0
}

func (s *stack) Push(node *treeNode) {
	s.nodes = append(s.nodes, node)
}

func (s *stack) Top() (*treeNode, error) {
	if s.Empty() {
		return nil, errEmptyStack
	}
	return s.nodes[len(s.nodes)-1], nil
}

func (s *stack) Pop() (*treeNode, error) {
	if s.Empty() {
		return nil, errEmptyStack
	}
	last := len(s.nodes) - 1
	node := s.nodes[last]
	s.nodes[last] = nil
	s.nodes = s.nodes[:last]
	return node, nil
}
