package piscine

func ListSize(l *List) int {
  count := 0
  for l.Head != nil {
    count++
  }
  return count
}
