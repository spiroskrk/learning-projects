package piscine

func CollatzCountdown(start int) int {
	// 1. Error handling for non-positive integers
	if start <= 0 {
		return -1
	}

	// 2. The BASE CASE: Stop when you reach 1
	if start == 1 {
		return 0
	}

	// 3. Recursive steps
	if start%2 == 0 {
		return 1 + CollatzCountdown(start/2)
	} else {
		return 1 + CollatzCountdown(start*3+1)
	}
}
