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
