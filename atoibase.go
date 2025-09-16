package student

func AtoiBase(s string, base string) int {
	for i := 0; i < len(base); i++ {
		for k := i + 1; k < len(base); k++ {
			if (base[i] == base[k] && k != i) || (base[i] == '-' || base[i] == '+') || (len(base) < 2) {
				return 0
			}
		}
	}
	var digits []int

	for i := 0; i < len(s); i++ {
		for k := 0; k < len(base); k++ {
			if s[i] == base[k] {
				digits = append(digits, k)
			}
		}
	}

	var result int

	k := len(digits) - 1

	for i := 0; i < len(digits); i++ {

		result = result + digits[i]*IterativePower(len(base), k)

		k--
	}

	return result
}
