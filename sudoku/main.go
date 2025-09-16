package main

import (
	"fmt"
	"os"
	"time"

	"github.com/01-edu/z01"
)

var globalcount int

func main() {
	start := time.Now()
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	for i := 1; i < len(os.Args); i++ {
		if len(os.Args[i]) != 9 {
			fmt.Println("Error")
			return
		}
	}

	Arr := toArray(os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], os.Args[7], os.Args[8], os.Args[9])

	var zeros [][]int

	for i := 0; i <= 8; i++ {
		for j := 0; j <= 8; j++ {
			if Arr[i][j] == 0 {
				zeros = append(zeros, []int{i, j, 0})
			}
		}
	}

	Pass := true

	for t := 0; t < len(zeros); {
		i, j, count := zeros[t][0], zeros[t][1], zeros[t][2]

		Arr, Pass = Valid(i, j, count, Arr)
		globalcount++
		if !Pass {
			Arr[i][j] = 0
			zeros[t][2] = 0
			t--

			if t < 0 {
				fmt.Println("Error")
				return
			}
			Arr[zeros[t][0]][zeros[t][1]] = 0
			zeros[t][2]++
		} else {
			t++
		}
	}

	Arr2 := Arr

	for t := 0; t < len(zeros); t++ {
		zeros[t][2] = 0
		Arr[zeros[t][0]][zeros[t][1]] = 0
	}

	for t := len(zeros) - 1; t >= 0; {
		i, j, count := zeros[t][0], zeros[t][1], zeros[t][2]

		Arr, Pass = Valid(i, j, count, Arr)

		if !Pass {
			Arr[i][j] = 0
			zeros[t][2] = 0
			t++

			if t >= len(zeros) {
				fmt.Println("Error")
				return
			}
			Arr[zeros[t][0]][zeros[t][1]] = 0
			zeros[t][2]++
		} else {
			t--
		}
	}

	for i := 0; i <= 8; i++ {
		for j := 0; j <= 8; j++ {
			if Arr[i][j] != Arr2[i][j] {
				fmt.Println("Error")
				return
			}
		}
	}
	duration := time.Since(start)
	fmt.Println(globalcount, "Counts of Iterations")
	fmt.Println(duration, "time of Func")
	ArrayPrint(Arr)
}

func toArray(a, b, c, d, e, f, g, h, j string) [9][9]int {
	Arr1 := []string{a, b, c, d, e, f, g, h, j}
	var Arr [9][9]int
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			Arr[i][j] = Numbers(string(Arr1[i][j]))
		}
	}
	return Arr
}

func Numbers(s string) int {
	if s == "0" {
		return 0
	} else if s == "1" {
		return 1
	} else if s == "2" {
		return 2
	} else if s == "3" {
		return 3
	} else if s == "4" {
		return 4
	} else if s == "5" {
		return 5
	} else if s == "6" {
		return 6
	} else if s == "7" {
		return 7
	} else if s == "8" {
		return 8
	} else if s == "9" {
		return 9
	}
	return 0
}

func ArrayPrint(Arr [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(rune(Arr[i][j] + '0'))
			if j != 8 {
				z01.PrintRune(' ')
			}

		}
		z01.PrintRune('\n')
	}
}

func Valid(i int, j int, count int, Arr [9][9]int) ([9][9]int, bool) {
	var valids []int
	q := true

	if i >= 0 && i <= 2 {
		if j >= 0 && j <= 2 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 0; k <= 2; k++ {
					for l := 0; l <= 2; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 3 && j <= 5 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 0; k <= 2; k++ {
					for l := 3; l <= 5; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 6 && j <= 8 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 0; k <= 2; k++ {
					for l := 6; l <= 8; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		}
	} else if i >= 3 && i <= 5 {
		if j >= 0 && j <= 2 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 3; k <= 5; k++ {
					for l := 0; l <= 2; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 3 && j <= 5 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 3; k <= 5; k++ {
					for l := 3; l <= 5; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 6 && j <= 8 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 3; k <= 5; k++ {
					for l := 6; l <= 8; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		}
	} else if i >= 6 && i <= 8 {
		if j >= 0 && j <= 2 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 6; k <= 8; k++ {
					for l := 0; l <= 2; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 3 && j <= 5 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 6; k <= 8; k++ {
					for l := 3; l <= 5; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		} else if j >= 6 && j <= 8 {
			for t := 1; t <= 9; t++ {
				q = true
				for k := 6; k <= 8; k++ {
					for l := 6; l <= 8; l++ {
						if Arr[k][l] == t && q {
							q = false
						}
					}
				}
				if q {
					valids = append(valids, t)
				}
			}
		}
	}

	for t := 1; t <= 9; t++ {
		q = true
		for k := 0; k <= 8; k++ {
			if Arr[i][k] == t && q {
				q = false
			}
		}
		if q {
			valids = append(valids, t)
		}
	}

	for t := 1; t <= 9; t++ {
		q = true
		for k := 0; k <= 8; k++ {
			if Arr[k][j] == t && q {
				q = false
			}
		}
		if q {
			valids = append(valids, t)
		}
	}

	var finalValid []int

	for t := 0; t < len(valids); t++ {
		count1 := 1
		for k := t + 1; k < len(valids); k++ {
			if valids[t] == valids[k] {
				count1++
			}
		}

		if count1 == 3 {

			add := false
			for _, v := range finalValid {
				if v == valids[t] {
					add = true
					break
				}
			}
			if !add {
				finalValid = append(finalValid, valids[t])
			}
		}
	}

	if len(finalValid) == 0 {
		return Arr, false
	}

	if count < len(finalValid) {
		Arr[i][j] = finalValid[count]
		return Arr, true
	}

	return Arr, false
}
