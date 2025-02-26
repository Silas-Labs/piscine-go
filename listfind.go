package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	newNode := l.Head
	for newNode != nil {
		if comp(newNode.Data, ref) {
			return &newNode.Data
		}
		newNode = newNode.Next
	}
	return nil
}
