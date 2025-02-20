package main

import "github.com/01-edu/z01"

type Door struct {
	state int
}

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func CloseDoor(ptrDoor *Door) {
	PrintStr("Door Closing...")
	ptrDoor.state = CLOSE
}

func OpenDoor(ptrDoor *Door) {
	PrintStr("Door Opening...\n")
	ptrDoor.state = CLOSE
}

func IsDoorOpen(ptrDoor *Door) bool {
	PrintStr("Is the door opened? \n")
	if ptrDoor.state == OPEN {
		PrintStr("Yes\n")
		return true
	}
	PrintStr("No\n")
	return false
}

func IsDoorClose(ptrDoor *Door) bool {
	PrintStr("Is the door closed? \n")
	if ptrDoor.state == CLOSE {
		PrintStr("Yes\n")
		return true
	}
	PrintStr("No\n")
	return false
}

func main() {
	door := &Door{}

	OpenDoor(door)
	if IsDoorClose(door) {
		OpenDoor(door)
	}
	if IsDoorOpen(door) {
		CloseDoor(door)
	}
	if door.state == OPEN {
		CloseDoor(door)
	}
}

const (
	OPEN  = 1
	CLOSE = 0
)
