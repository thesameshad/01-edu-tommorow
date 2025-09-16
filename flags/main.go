package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) == 2 && os.Args[1][0] != '-' {
		fmt.Println(os.Args[1])
		return
	}

	q := ""
	result := ""
	for i := 0; i < 4; i++ {
		if len(os.Args) <= 1 || os.Args[1] == "--help" || os.Args[1] == "-h" {
			fmt.Println("--insert")
			fmt.Println("  -i")
			fmt.Println("	 This flag inserts the string into the string passed as argument.")
			fmt.Println("--order")
			fmt.Println("  -o")
			fmt.Println("	 This flag will behave like a boolean, if it is called it will order the argument.")
			return
		} else if i == 0 && (len(os.Args[1]) > 2 && (os.Args[1][:3] == "--i" || os.Args[1][:2] == "-i")) {
			if len(os.Args[1]) > 3 && os.Args[1][:3] == "--i" {
				q = os.Args[1][9:]
			} else {
				q = os.Args[1][3:]
			}
			if os.Args[2][0] != '-' {
				fmt.Println(os.Args[2] + q)
				return
			}
		} else if os.Args[1] == "--order" || os.Args[1] == "-o" {
			args := []rune(os.Args[2])
			for i := 0; i < len(args); i++ {
				for j := i + 1; j < len(args); j++ {
					if args[i] > args[j] {
						args[i], args[j] = args[j], args[i]
					}
				}
			}
			for _, arg := range args {
				z01.PrintRune(arg)
			}
			z01.PrintRune('\n')
			return
		} else if len(os.Args) > 2 && (os.Args[2] == "--order" || os.Args[2] == "-o") {
			if q != "" {
				result = q + os.Args[3]
			}
			args := []rune(result)
			for i := 0; i < len(args); i++ {
				for j := i + 1; j < len(args); j++ {
					if args[i] > args[j] {
						args[i], args[j] = args[j], args[i]
					}
				}
			}
			for _, arg := range args {
				z01.PrintRune(arg)
			}
			z01.PrintRune('\n')
			return
		}
	}
}
