package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		z01.PrintRune('\n')
		return
	}

	words := os.Args[1]

	for i := 2; i < len(os.Args); i++ {
		words = words + " " + os.Args[i]
	}

	words_rune := []rune(words)

	var words_a []rune
	for i := 0; i < 2; i++ {
		if len(words_a) == 0 {
			for k := 0; k < len(words_rune); k++ {
				if words_rune[k] == 'A' || words_rune[k] == 'a' || words_rune[k] == 'E' || words_rune[k] == 'e' || words_rune[k] == 'I' || words_rune[k] == 'i' || words_rune[k] == 'O' || words_rune[k] == 'o' || words_rune[k] == 'U' || words_rune[k] == 'u' {
					words_a = append(words_a, rune(words_rune[k]))
				}
			}
		} else if len(words_a) != 0 {
			for k := 0; k < len(words_rune); k++ {
				if words_rune[k] == 'A' || words_rune[k] == 'a' || words_rune[k] == 'E' || words_rune[k] == 'e' || words_rune[k] == 'I' || words_rune[k] == 'i' || words_rune[k] == 'O' || words_rune[k] == 'o' || words_rune[k] == 'U' || words_rune[k] == 'u' {
					words_rune[k] = words_a[len(words_a)-1]
					words_a = words_a[:len(words_a)-1]
				}
			}
		}
	}

	for i := 0; i < len(words_rune); i++ {
		z01.PrintRune(words_rune[i])
	}
	z01.PrintRune('\n')
}
