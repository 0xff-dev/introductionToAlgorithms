package leetcode

func generateTrees(n int) []*TreeNode {
	r := make([][]*TreeNode, 9)
	r[0] = []*TreeNode{nil}
	r[1] = []*TreeNode{&TreeNode{Val: 1, Left: nil, Right: nil}}
	r[2] = []*TreeNode{&TreeNode{Val: 1, Left: nil, Right: &TreeNode{Val: 2, Left: nil, Right: nil}}, &TreeNode{Val: 2, Left: &TreeNode{Val: 1, Left: nil, Right: nil}, Right: nil}}

	for idx := 3; idx <= n; idx++ {
		r[idx] = make([]*TreeNode, 0)

		for topNum := 1; topNum <= idx; topNum++ {
			for _, lChild := range r[topNum-1] {
				for _, rChild := range r[idx-topNum] {
					treeRoot := &TreeNode{Val: topNum, Left: nil, Right: nil}
					treeRoot.Left = lChild
					if rChild != nil {
						tmpRChild := &TreeNode{Val: rChild.Val + topNum, Left: nil, Right: nil}
						copyTree(rChild, tmpRChild, topNum)
						treeRoot.Right = tmpRChild
					}
					r[idx] = append(r[idx], treeRoot)
				}
			}
		}
	}
	return r[n]
}

func copyTree(tree *TreeNode, other *TreeNode, topNum int) {
	if tree == nil {
		return
	}

	if tree.Left != nil {
		other.Left = &TreeNode{Val: tree.Left.Val + topNum, Left: nil, Right: nil}
		copyTree(tree.Left, other.Left, topNum)
	}
	if tree.Right != nil {
		other.Right = &TreeNode{Val: tree.Right.Val + topNum, Left: nil, Right: nil}
		copyTree(tree.Right, other.Right, topNum)
	}

}
