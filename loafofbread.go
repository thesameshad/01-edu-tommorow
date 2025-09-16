package student

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Output\n"
	}
	flag := false
	count := 0
	var result []rune
	for _, char := range str {
		if flag {
			flag = false
			continue
		}
		if char == ' ' {
			continue
		}
		result = append(result, char)
		count++
		if count == 5 {
			result = append(result, ' ')
			count = 0
			flag = true
		}
	}
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	return string(result) + "\n"
}
