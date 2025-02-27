package piscine

func BTreeMax(root *TreeNode) *TreeNode {
	var max = root
	if root == nil {
		return nil
	}
	if root.Right == nil {
		return root
	}
	for root.Right != nil {
		if root.Right.Data > root.Data {
			max = root.Right
		}
		root = root.Right
	}
	return max
}
