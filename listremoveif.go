package piscine

type List struct {
	Head *NodeL
	Tail *NodeL
}

type NodeL struct {
	Data interface{}
	Next *NodeL
}

func ListRemoveIf(l *List, data_ref interface{}) {
	if l == nil {
		return
	}
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}
	if l.Head == nil {
		l.Tail = nil
		return
	}
	newNode := l.Head
	for newNode.Next != nil {
		if newNode.Next.Data == data_ref {
			newNode.Next = newNode.Next.Next
		} else {
			newNode = newNode.Next
		}
	}
	l.Tail = newNode
}
