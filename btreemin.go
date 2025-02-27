package piscine

func BTreeMin(root *TreeNode) *TreeNode {
	min := root
	if root == nil {
		return nil
	}
	if root.Left == nil {
		return root
	}
	for root.Left != nil {
		if root.Left.Data < root.Data {
			min = root.Left
		}
		root = root.Left
	}
	return min
}
