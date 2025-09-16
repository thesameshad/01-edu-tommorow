package main

import (
	"os"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	firstvalue := 0
	minus := false
	for i := 0; i < len(os.Args[1]); i++ {
		if string(os.Args[1][0]) == "-" && i == 0 {
			minus = true
		} else {
			value, pass := numbers(string(os.Args[1][i]))
			if !pass {
				return
			}

			firstvalue = firstvalue*10 + value
		}
	}

	if minus {
		firstvalue *= -1
		minus = false
	}

	secondvalue := 0
	for i := 0; i < len(os.Args[3]); i++ {
		if string(os.Args[3][0]) == "-" && i == 0 {
			minus = true
		} else {
			value, pass := numbers(string(os.Args[3][i]))
			if !pass {
				return
			}

			secondvalue = secondvalue*10 + value
		}
	}

	if minus {
		secondvalue *= -1
		minus = false
	}

	answer := 0
	if len(os.Args[2]) == 1 {
		if os.Args[2] == "+" {
			answer = firstvalue + secondvalue
		} else if os.Args[2] == "-" {
			answer = firstvalue - secondvalue
		} else if os.Args[2] == "/" {

			if secondvalue == 0 {
				os.Stdout.Write([]byte("No division by 0\n"))
				return
			}
			answer = firstvalue / secondvalue
		} else if os.Args[2] == "*" {
			answer = firstvalue * secondvalue
		} else if os.Args[2] == "%" {
			if secondvalue == 0 {
				os.Stdout.Write([]byte("No modulo by 0\n"))
				return
			}
			answer = firstvalue % secondvalue

		} else {
			return
		}
	} else {
		return
	}

	if answer == -9223372036854775805 || answer == 9223372036854775805 || answer > 9223372036854775805 || answer < -9223372036854775805 {
		return
	}

	os.Stdout.Write([]byte(intToString(answer) + "\n"))
}

func numbers(s string) (int, bool) {
	if s == "0" {
		return 0, true
	} else if s == "1" {
		return 1, true
	} else if s == "2" {
		return 2, true
	} else if s == "3" {
		return 3, true
	} else if s == "4" {
		return 4, true
	} else if s == "5" {
		return 5, true
	} else if s == "6" {
		return 6, true
	} else if s == "7" {
		return 7, true
	} else if s == "8" {
		return 8, true
	} else if s == "9" {
		return 9, true
	}
	return 0, false
}

func intToString(n int) string {
	if n == 0 {
		return "0"
	}

	negative := false
	if n < 0 {
		negative = true
		n = -n
	}

	var digits []byte
	for n > 0 {
		digit := byte(n % 10)
		digits = append([]byte{'0' + digit}, digits...) // prepend
		n /= 10
	}

	if negative {
		digits = append([]byte{'-'}, digits...)
	}

	return string(digits)
}
