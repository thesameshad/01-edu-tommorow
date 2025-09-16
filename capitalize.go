package student

func Capitalize(s string) string {
	str := []rune(s)

	for i := 0; i < len(str); i++ {
		if i == 0 && str[i] >= 'a' && str[i] <= 'z' {
			str[i] = str[i] - 32
		} else if i == 0 {
			continue
		} else if !((str[i-1] >= 'A' && str[i-1] <= 'Z') || (str[i-1] >= '0' && str[i-1] <= '9') || (str[i-1] >= 'a' && str[i-1] <= 'z')) && (str[i] >= 'a' && str[i] <= 'z') {
			str[i] = str[i] - 32
		} else if ((str[i-1] >= 'A' && str[i-1] <= 'Z') || (str[i-1] >= '0' && str[i-1] <= '9') || (str[i-1] >= 'a' && str[i-1] <= 'z')) && (str[i] >= 'A' && str[i] <= 'Z') {
			str[i] = str[i] + 32
		}
	}

	return string(str)
}
