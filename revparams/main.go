package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	for i := len(os.Args) - 1; i >= 1; i-- {
		q := []rune(os.Args[i])

		for k := 0; k < len(q); k++ {
			z01.PrintRune(q[k])
		}

		z01.PrintRune('\n')
	}
}
