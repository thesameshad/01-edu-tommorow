package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	q := []rune(os.Args[0])
	for i := 2; i < len(q); i++ {
		z01.PrintRune(q[i])
	}
	z01.PrintRune('\n')
}
