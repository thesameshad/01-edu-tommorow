package student

func BasicAtoi(s string) int {
	runes := []rune(s)

	result := 0

	for i := 0; i < len(runes); i++ {
		if !(runes[0] == '0' && runes[0] == '+' && runes[0] == '-') {
			if runes[i] >= '0' && runes[i] <= '9' {
				digit := int(runes[i] - '0')

				result = result*10 + digit
			}
		} else {
			runes = runes[1:]
			i--
		}
	}

	return result
}
