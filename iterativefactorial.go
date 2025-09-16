package student

func IterativeFactorial(nb int) int {
	factorial := 1
	if nb >= 0 && nb < 66 {
		for i := 1; i <= nb; i++ {
			factorial = factorial * i
		}
	} else {
		return 0
	}

	if factorial < 0 {
		return 0
	} else {
		return factorial
	}
}
