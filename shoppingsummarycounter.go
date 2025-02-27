package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	receipt := make(map[string]int)
	stop := 0
	for i, v := range str {
		if v == ' ' {
			receipt[str[stop:i]] += 1
			stop = i + 1
		}
	}
	receipt[str[stop:]] += 1
	return receipt
}
