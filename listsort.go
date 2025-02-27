package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil {
		return nil
	}
	sorted := true
	for sorted {
		sorted = false
		newNode := l
		for newNode.Next != nil {
			if newNode.Data > newNode.Next.Data {
				newNode.Data, newNode.Next.Data = newNode.Next.Data, newNode.Data
				sorted = true
			}
			newNode = newNode.Next
		}
	}
	return l
}
