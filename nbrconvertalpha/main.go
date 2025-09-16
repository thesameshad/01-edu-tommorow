package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		return
	}

	upper := false
	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	for _, arg := range args {

		n := 0
		for i := 0; i < len(arg); i++ {
			if arg[i] < '0' || arg[i] > '9' {
				n = -1
				break
			}
			n = n*10 + int(arg[i]-'0')
		}

		if n < 1 || n > 26 {
			z01.PrintRune(' ')
		} else {
			var letter rune
			if upper {
				letter = rune(n + 64)
			} else {
				letter = rune(n + 96)
			}
			z01.PrintRune(letter)
		}
	}

	z01.PrintRune('\n')
}
