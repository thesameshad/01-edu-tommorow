package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

// func main() {
// 	if len(os.Args) >= 2 {
// 		for _, v := range os.Args[1:] {
// 			data, err := os.ReadFile(v)
// 			if err != nil {
// 				printStr("ERROR: " + err.Error() + "\n")
// 				os.Exit(1)
// 			}
// 			printStr(string(data))
// 		}
// 	} else if len(os.Args) == 1 {
// 		input, err := io.ReadAll(os.Stdin)
// 		printStr(string(input))
// 		if err != nil {
// 			printStr("ERROR: " + err.Error() + "\n")
// 			os.Exit(1)
// 		}
// 	}
// }

func printStr(s string) {
	for _, v := range s {
		z01.PrintRune(v)
	}
}

func main() {
	q := os.Args[1:]

	if len(q) > 0 {
		for i := 0; i < len(q); i++ {
			data, err := os.Open(q[i])
			if err != nil {
				printStr("ERROR: " + err.Error() + "\n")
				os.Exit(1)
			}
			data2, _ := io.ReadAll(data)
			printStr(string(data2))
		}
	} else {
		data2, err := io.ReadAll(os.Stdin)
		if err != nil {
			printStr("ERROR: " + err.Error() + "\n")
			os.Exit(1)
		}

		printStr(string(data2))
	}
}
