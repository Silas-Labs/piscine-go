package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	if l.Next != nil {
		count := 0
		for l.Next != nil {
			if count == pos {
				return l
			} else {
				count++
				l = l.Next
			}
		}
	}
	return nil
}
