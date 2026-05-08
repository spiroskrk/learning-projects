package main

import (
	"os"
)

// Technique: Manual Atoi with Error Tracking
func parseNumber(s string) (int, bool) {
	res := 0
	sign := 1
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if len(s) == 0 {
		return 0, false
	}
	for _, char := range s {
		if char < '0' || char > '9' {
			return 0, false
		}
		prev := res
		res = res*10 + int(char-'0')
		// Technique: Overflow check during parsing
		if res < 0 || (res/10 != prev && res != 0) {
			return 0, false
		}
	}
	return res * sign, true
}

// Technique: Manual Itoa with Sign Handling
func printNumber(n int) {
	if n == 0 {
		os.Stdout.Write([]byte{'0'})
		return
	}
	if n < 0 {
		os.Stdout.Write([]byte{'-'})
		// Handle MinInt64 specifically to avoid overflow on n = -n
		if n == -9223372036854775808 {
			os.Stdout.Write([]byte("9223372036854775808"))
			return
		}
		n = -n
	}
	var res []byte
	for n > 0 {
		res = append([]byte{byte(n%10 + '0')}, res...)
		n /= 10
	}
	os.Stdout.Write(res)
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := parseNumber(os.Args[1])
	b, ok2 := parseNumber(os.Args[3])
	op := os.Args[2]

	if !ok1 || !ok2 {
		return
	}

	var result int
	// Technique: Operation Validation & Overflow Guard
	switch op {
	case "+":
		result = a + b
		if (b > 0 && a > 9223372036854775807-b) || (b < 0 && a < -9223372036854775808-b) {
			return
		}
	case "-":
		result = a - b
		if (b < 0 && a > 9223372036854775807+b) || (b > 0 && a < -9223372036854775808+b) {
			return
		}
	case "*":
		if a != 0 && b != 0 {
			result = a * b
			if result/b != a {
				return
			}
		} else {
			result = 0
		}
	case "/":
		if b == 0 {
			os.Stdout.Write([]byte("No division by 0\n"))
			return
		}
		result = a / b
	case "%":
		if b == 0 {
			os.Stdout.Write([]byte("No modulo by 0\n"))
			return
		}
		result = a % b
	default:
		return
	}

	printNumber(result)
	os.Stdout.Write([]byte{'\n'})
}
