package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if node == nil || rplc == nil {
		return nil
	}
	if root == node {
		root = rplc
		return root
	} else {
		if root.Data > node.Data {
			root.Left = BTreeTransplant(root.Left, node, rplc)
		} else {
			root.Right = BTreeTransplant(root.Right, node, rplc)
		}
	}
	return root
}
