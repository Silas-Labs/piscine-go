package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var foo food
	if order == "chips" {
		foo.preptime = 10
		return 10
	} else if order == "burger" {
		foo.preptime = 15
		return 15
	} else if order == "nuggets" {
		foo.preptime = 12
		return 12
	} else {
		return 404
	}
}
