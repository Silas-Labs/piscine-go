package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if node == nil || rplc == nil {
		return nil
	}
	for root.Data != node.Data {
		if root.Data > node.Data {
			root = root.Left
		} else {
			root = root.Right
		}
	}
	root = rplc
	return root
}
