// package main

// import (
// 	"fmt"
// 	"os"
// )

// func main() {
// 	if len(os.Args) == 2 {
// 		data, err := os.ReadFile(os.Args[1])
// 		if err != nil {
// 			fmt.Print("ERROR: " + err.Error())
// 		}
// 		fmt.Print(string(data))
// 	} else if len(os.Args) > 2 {
// 		fmt.Println("Too many arguments")
// 	} else if len(os.Args) < 2 {
// 		fmt.Println("File name missing")
// 	}
// }

package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	q := os.Args[1:]

	if len(q) == 1 {
		w, err := os.Open(q[0])
		if err != nil {
			fmt.Print("ERROR: " + err.Error())
			return
		}

		w2, _ := io.ReadAll(w)

		fmt.Print(string(w2))
	} else if len(q) == 0 {
		fmt.Println("File name missing")
	} else {
		fmt.Println("Too many arguments")
	}
}
