package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	output := ""
	quadchecker := []string{}
	args, _ := io.ReadAll(os.Stdin)
	countX := 0
	countY := 0

	if len(args) != 2 {
		fmt.Println("Not a quad function")
		return
	}
	for x := 0; x < len(args); x++ {
		if args[x] == 10 {
			countY++
			if countX == 0 {
				countX = x - 0
			}
		}
		output += string(args[x])
	}

	quads := map[string]string{
		"[QuadA]": QuadA(countX, countY),
		"[QuadB]": QuadB(countX, countY),
		"[QuadC]": QuadC(countX, countY),
		"[QuadD]": QuadD(countX, countY),
		"[QuadE]": QuadE(countX, countY),
	}
	index := 0
	for key, quad := range quads {
		if quad == output {
			if index == len(quads)-1 {
				quadchecker = append(quadchecker, key+" ["+strconv.Itoa(countX)+"] "+"["+strconv.Itoa(countY)+"]")
			} else {
				quadchecker = append(quadchecker, key+" ["+strconv.Itoa(countX)+"] "+"["+strconv.Itoa(countY)+"] ||")
			}
		}
		index++
	}
	fmt.Println(quadchecker)
}

func QuadA(x, y int) string {
	quadA := ""
	if x <= 0 || y <= 0 {
		return "Not a valid quad function\n"
	}

	for row := 1; row <= y; row++ {
		if row == 1 || row == y {
			for column := 1; column <= x; column++ {
				if column == 1 {
					quadA += "o"
				} else if column == x {
					quadA += "o"
				} else {
					quadA += "-"
				}
			}

		} else {
			for column := 1; column <= x; column++ {
				if column == 1 {
					quadA += "|"
				} else if column == x {
					quadA += "|"
				} else {
					quadA += " "
				}
			}
		}
		quadA += "\n"
	}
	return quadA
}

func QuadB(x, y int) string {
	quadB := ""
	if x <= 0 || y <= 0 {
		return "Invalid quad function"
	}
	//at the start we print "/***\"
	for row := 1; row <= y; row++ {
		if row == 1 {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadB += "/"
				} else if col == x {
					quadB += "\\"
				} else {
					quadB += "*"
				}
			}
		} else if row == y {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadB += "\\"
				} else if col == x {
					quadB += "/"
				} else {
					quadB += "*"
				}
			} 
		} else {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadB += "*"
				} else if col == x {
					quadB += "*"
				} else {
					quadB += " "
				}
			}
		}
		quadB += "\n"
	}
	return quadB
}

func QuadC(x, y int) string {
	quadC := ""
	if x <= 0 || y <= 0 {
		return "Not a valid quad function"
	}
	for row := 1; row <= y; row++ {
		if row == 1 {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadC += "A"
				} else if col == x {
					quadC += "A"
				} else {
					quadC += "B"
				}
			}
		} else if row == y {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadC += "C"
				} else if col == x {
					quadC += "C"
				} else {
					quadC += "B"
				}
			}
		} else {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadC += "B"
				} else if col == x {
					quadC += "B"
				} else {
					z01.PrintRune(' ')
					quadC += " "
				}
			}
		}
		quadC += "\n"
	}
	return quadC
}

func QuadD(x, y int) string {
	quadD := ""
	if x <= 0 || y <= 0 {
		return "Not a valid quad function"
	}

	for row := 1; row <= y; row++ {
		if row == 1 || row == y {
			for column := 1; column <= x; column++ {
				if column == 1 {
					quadD += "C"
				} else if column == x {
					quadD += "C"
				} else {
					quadD += "B"
				}
			}
		} else {
			for column := 1; column <= x; column++ {
				if column == 1 {
					quadD += "B"
				} else if column == x {
					quadD += "C"
				} else {
					quadD += " "
				}
			}
		}
		quadD += "\n"
	}
	return quadD
}

func QuadE(x, y int) string {
	quadE := ""
	if x <= 0 || y <= 0 {
		return "Not a valid quad function"
	}
	for row := 1; row <= y; row++ {
		if row == 1 {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadE += "A"
				} else if col == x {
					quadE += "C"
				} else {
					quadE += "B"
				}
			}
		} else if row == y {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadE += "C"
				} else if col == x {
					quadE += "A"
				} else {
					quadE += "B"
				}
			}
		} else {
			for col := 1; col <= x; col++ {
				if col == 1 {
					quadE += "B"
				} else if col == x {
					quadE += "B"
				} else {
					quadE += " "
				}
			}
		}
		quadE += "\n"
	}
	return quadE
}
