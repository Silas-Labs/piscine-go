package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if node.Data < root.Data {
		root.Left = BTreeDeleteNode(root.Left, node)
	} else if node.Data > root.Data {
		root.Right = BTreeDeleteNode(root.Right, node)
	} else {
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}
		successor := BTreeMin(root.Right)
		root.Data = successor.Data
		root.Right = BTreeDeleteNode(root.Right, successor)
	}
	return root
}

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
