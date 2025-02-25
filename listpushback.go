package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	n := &NodeL{Data: data, Next: nil}
	if l.Head == nil {
		l.Head = n
		return
	}
	current := l.Head
	for current.Next != nil {
		current = current.Next
	}
	current.Next = n
}
