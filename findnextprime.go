package student

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	} else {
		for i := nb; i <= nb+200; i++ {
			if IsPrime(i) {
				return i
			}
		}
	}
	return nb
}
