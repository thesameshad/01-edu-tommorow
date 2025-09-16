package student

import "fmt"

func Grouping(str, char string) {
	if len(str) == 0 || len(char) == 0 {
		return
	}

	strings := SlicerDicer(str)

	var chars []string
	char = char[1 : len(char)-1]
	for i := 0; i < len(char); i++ {
		if char[i] == '|' {
			chars = append(chars, char[:i])
			char = char[i+1:]
		}
	}
	chars = append(chars, char)

	count := 1

	for i := 0; i < len(strings); i++ {
		for t := 0; t < len(chars); t++ {
			substringLength := len(chars[t])
			for j := 0; j <= len(strings[i])-substringLength; j++ {
				if strings[i][j:j+substringLength] == chars[t] {
					fmt.Printf("%d. %s\n", count, strings[i])
					count++
					break
				}
			}
		}
	}
}

func SlicerDicer(str string) []string {
	var strings []string

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' || str[i] == '.' || str[i] == ',' {
			if str[:i] != "" {
				strings = append(strings, str[:i])
			}
			str = str[i+1:]
			i = -1
		}
	}
	strings = append(strings, str)

	return strings
}
