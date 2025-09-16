package student

func Atoi(s string) int {
	runes := []rune(s)
	bools1 := 0
	result := 0

	for i := 0; i < len(runes); i++ {
		if !(runes[0] == '0' || runes[0] == '+' || runes[0] == '-') {
			if runes[i] >= '0' && runes[i] <= '9' {
				digit := int(runes[i] - '0')

				result = result*10 + digit
			} else {
				return 0
			}
		} else if runes[0] == '0' {
			runes = runes[1:]
			i--
		} else if runes[0] == '-' {
			if bools1 != 0 {
				return 0
			}
			bools1 = 1
			runes = runes[1:]
			i--
		} else if runes[0] == '+' {
			if bools1 != 0 {
				return 0
			}
			bools1 = 2
			runes = runes[1:]
			i--
		}
	}

	if bools1 == 1 {
		return result * -1
	}

	return result
}
