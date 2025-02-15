package piscine

func Split(s, sep string) []string {
  nextWord:=""
  sepChar := []string{}
  newString :=[]string{}

  for , value := range sep {
    sepChar = append(sepChar, string(value))
  }
  for indexA,value := range s {
    newString += string(value)
    for indexB, sep := range sepChar {
      if s[indexA+indexB] == sepChar[indexB] {
        newString = append(newString,value)
        newString =""
      } else {
        nextWord += string(value)
      }
    }
  }
  newString = append(newString,value)
  return newString
}
