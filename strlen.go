package piscine

func StrLen(s string) int {
  size:=0

  for i,_ := range s{
    size = i+1
  }
  return size
}
