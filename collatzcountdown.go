package piscine

func CollatzCountdown(start int) int {
	count := 0
	if start <= 0 {
		return -1
	} else if start == 1 {
		return count
	} else {
		for start != 1 {
			if start%2 == 0 {
				start = start / 2
				count++
			} else {
				start = start*3 + 1
				count++
			}
		}
	}
	return count
}
