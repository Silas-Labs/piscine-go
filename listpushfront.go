package piscine

func ListPushFront(l *List, data interface{}) {
	if l.Head != nil {
		n := &NodeL{Data: data, Next: l.Tail}
		l.Head = n
	}
}
