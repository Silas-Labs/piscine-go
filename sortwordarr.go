package piscine

func SortWordArr(a []string) {
  for i,v := range a {
    for j,w := range a{
      if v < w {
        a[i],a[j] = a[j],a[i]
      }
    }
  }
}
