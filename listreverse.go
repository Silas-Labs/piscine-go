package piscine

func ListReverse(l *List) {
	if l.Head == nil || l.Head.Next == nil {
		return
	}
	var temp *NodeL
	l.Tail = l.Head
	for l.Head != nil {
		next := l.Head.Next
		l.Head.Next = temp
		temp = l.Head
		l.Head = next
	}
	l.Head = temp
}
