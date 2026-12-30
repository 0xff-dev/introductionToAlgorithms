package leetcode

func nAryPreorder(root *NaryNode) []int {
	nodes := make([]int, 0)
	nAryPreorderAux(root, &nodes)
	return nodes
}

func nAryPreorderAux(root *NaryNode, nodes *[]int) {
	if root == nil {
		return
	}

	*nodes = append(*nodes, root.Val)
	if len(root.Children) > 0 {
		for idx := 0; idx < len(root.Children); idx++ {
			nAryPreorderAux(root.Children[idx], nodes)
		}
	}
}
