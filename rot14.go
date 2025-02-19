package piscine
//import "github.com/01-edu/z01"
//import "fmt"
func Rot14(s string) string {
  coded := ""
  for _, v := range s {
    if v >= 'A' && v<='Z'{
     if v > 'L'{
      coded+=string(v-12)
     } else {
        coded+=string(v+14)
     }
    } else if v >= 'a' && v<='z'{
      if v > 'l'{
      coded+=string(v-12)
     } else {
       coded+=string(v+14)
     }
    } else {
       coded+=string(v)
    }
  }
  return coded
}