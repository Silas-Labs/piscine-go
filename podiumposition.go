package piscine

func PodiumPosition(podium [][]string) [][]string {
	temp4, temp3, temp2, temp1 := []string{}, []string{}, []string{}, []string{}
	for i, v := range podium {
		if i == 1 {
			temp4 = v
		} else if i == 2 {
			temp3 = v
		} else if i == 3 {
			temp2 = v
		} else {
			temp1 = v
		}
	}
	newPodium := [][]string{temp2, temp3, temp4, temp1}
	return newPodium
}
