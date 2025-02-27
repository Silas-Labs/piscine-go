package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if node == nil || rplc == nil {
		return nil
	}
	parent := root
	for parent != nil && parent.Left != node && parent.Right != node {
		if parent.Data > node.Data {
			parent = parent.Left
		} else {
			parent = parent.Right
		}
	}

	if parent != nil {
		if parent.Left == node {
			parent.Left = rplc
		} else {
			parent.Right = rplc
		}
	}
	return root
}
