package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// 1. Initialize the structs for each menu item
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	// 2. Check if the item exists in our menu map
	item, exists := menu[order]
	if !exists {
		// Note: The subject asks for a 404 error message.
		// Since the return type is int, if this were a real task,
		// you might need to handle the message elsewhere,
		// but for the math to work in the test:
		return 404
	}

	return item.preptime
}
