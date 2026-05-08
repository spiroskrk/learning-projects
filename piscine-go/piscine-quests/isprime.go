package piscine

func IsPrime(nb int) bool {
	flag := true
	if nb <= 1 {
		return false
	}
	if nb == 2 {
		return true
	}
	if nb%2 == 0 {
		flag = false
		return flag
	}
	for i := 3; i*i <= nb; i += 2 {
		if nb%i == 0 {
			flag = false
			return flag
		}
	}
	return flag
}
