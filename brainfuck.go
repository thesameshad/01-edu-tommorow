package student

import (
	"fmt"

	"github.com/01-edu/z01"
)

func Brainfuck(str string) {
	q := str

	if !checkFuck(q) {
		fmt.Println("fuck off, it,s not brainfuck")
		return
	}

	var fuck [100]int
	m := 0

	for i := 0; i < len(q); i++ {
		switch q[i] {
		case '+':
			fuck[m]++
		case '-':
			fuck[m]--
		case '>':
			m++
		case '<':
			m--
		case '.':
			z01.PrintRune(rune(fuck[m]))
		case '[':
			if fuck[m] == 0 {
				for t := i; t < len(q); t++ {
					if q[t] == ']' {
						i = t
						break
					}
				}
			}
		case ']':
			for t := i; t >= 0; t-- {
				if q[t] == '[' {
					i = t - 1
					break
				}
			}
		default:
			fmt.Println("i don't know for what this def case, but ok, fuck off")

		}
	}
}

func checkFuck(str string) bool {
	for i := 0; i < len(str); i++ {
		if str[i] != '+' && str[i] != '-' && str[i] != '>' && str[i] != '<' && str[i] != '.' && str[i] != '[' && str[i] != ']' {
			return false
		}
	}
	return true
}
