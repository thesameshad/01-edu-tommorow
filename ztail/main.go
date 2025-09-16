package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s -c <num> <file1> [<file2>...]\n", os.Args[0])
		os.Exit(1)
	}

	c := os.Args[2]
	if os.Args[1] != "-c" {
		fmt.Fprintf(os.Stderr, "Invalid option: %s\n", os.Args[1])
		os.Exit(1)
	}

	n, err := parsePositiveInt(c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid number: %s\n", c)
		os.Exit(1)
	}

	exitStatus := 0
	files := os.Args[3:]
	hasPreviousOutput := false // Был ли уже вывод до этого

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: no such file or directory\n", file)
			exitStatus = 1
			hasPreviousOutput = true
			continue
		}

		if hasPreviousOutput {
			fmt.Println() // Перенос строки ТОЛЬКО если до этого был вывод
		}

		fmt.Printf("==> %s <==\n", file)
		if len(content) > 0 {
			start := len(content) - n
			if start < 0 {
				start = 0
			}
			fmt.Printf("%s", content[start:])
		}
		hasPreviousOutput = true
	}

	os.Exit(exitStatus)
}

func parsePositiveInt(s string) (int, error) {
	n := 0
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not a positive integer")
		}
		n = n*10 + int(ch-'0')
	}
	if n == 0 {
		return 0, fmt.Errorf("zero is not positive")
	}
	return n, nil
}
