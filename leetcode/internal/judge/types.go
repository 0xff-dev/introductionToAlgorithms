package judge

type ListNode struct {
	Val  int
	Next *ListNode
}

func (head *ListNode) Values() []int {
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Val)
	}
	return values
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func (root *TreeNode) LevelValues() [][]int {
	if root == nil {
		return nil
	}

	var levels [][]int
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		levelSize := len(queue)
		values := make([]int, 0, levelSize)
		for _, node := range queue[:levelSize] {
			values = append(values, node.Val)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		levels = append(levels, values)
		queue = queue[levelSize:]
	}
	return levels
}

type NaryNode struct {
	Val      int
	Children []*NaryNode
}

type QuadNode struct {
	Val         bool
	IsLeaf      bool
	TopLeft     *QuadNode
	TopRight    *QuadNode
	BottomLeft  *QuadNode
	BottomRight *QuadNode
}
