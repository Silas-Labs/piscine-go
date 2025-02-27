package piscine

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

package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
  if node == nil {
    return root
  }
  target := root
  if target == node {
    target = nil
  } else {
    if root.Data > node.Data {
      root.Left = BTreeDeleteNode(root.Left, node)
    } else {
       root.Right = BTreeDeleteNode(root.Right, node)
    }
  }
  return root
}
