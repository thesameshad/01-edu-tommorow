package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func isEven(nbr int) bool {
	return even(nbr) == 1
}

func main() {
	EvenMsg := "I have an odd number of arguments"
	OddMsg := "I have an even number of arguments"
	lengthOfArg := len(os.Args) - 1
	if isEven(lengthOfArg) {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}

func even(nbr int) int {
	return nbr % 2
}
