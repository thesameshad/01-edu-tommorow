package student

import (
	"github.com/01-edu/z01"
)

func EightQueens() {
	var results [8]int
	var printSolution func([]int)
	var isSafe func([]int, int, int) bool

	printSolution = func(res []int) {
		for _, pos := range res {
			z01.PrintRune(rune(pos + 1 + '0'))
		}
		z01.PrintRune('\n')
	}

	isSafe = func(res []int, row, col int) bool {
		for i := 0; i < row; i++ {
			if res[i] == col || abs(res[i]-col) == abs(i-row) {
				return false
			}
		}
		return true
	}

	var recursive func(int)
	recursive = func(row int) {
		if row == 8 {
			printSolution(results[:])
			return
		}

		for col := 0; col < 8; col++ {
			if isSafe(results[:], row, col) {
				results[row] = col
				recursive(row + 1)
			}
		}
	}

	recursive(0)
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
