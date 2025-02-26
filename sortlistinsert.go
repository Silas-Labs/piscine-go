package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{}
	newNode.Data = data_ref
	newNode.Next = nil
	if l == nil || l.Data >= newNode.Data {
		newNode.Next = l
		return newNode
	} else {
		node := l
		for node.Next != nil && node.Next.Data < newNode.Data {
			node = node.Next
		}
		newNode.Next = node.Next
		node.Next = newNode
	}
	return l
}
