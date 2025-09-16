package student

func ConvertBase(nbr, baseFrom, baseTo string) string {
	s := AtoiBase(nbr, baseFrom)
	return PrintNbrBasev2(s, baseTo)
}

func PrintNbrBasev2(nbr int, base string) string {
	x := nbr
	minus := 0
	var digitality []rune
	base_ok := 0
	result := ""

	if x == -9223372036854775808 {
		result += "-"
		result += PrintNbrBasev2(-(x / len(base)), base)
		result += PrintNbrBasev2(x%len(base)*-1, base)
		return result
	}

	if x < 0 {
		x = x * -1
		minus = 1
	} else if x == 0 {
		result += string(base[0])
		base_ok = 1
	}

	if len(base) >= 2 {

		for i := 0; i < len(base); i++ {
			if base_ok == 0 {
				for k := i + 1; k < len(base); k++ {
					if (base[i] == base[k] && k != i) || (base[i] == '-' || base[i] == '+') {
						result += "NV"
						base_ok = 1
						break
					}
				}
			}
		}

		if x < len(base) && base_ok == 0 {
			if minus == 1 {
				result += "-"
			}
			result += string(base[x])
		} else if base_ok == 0 {
			digit := x

			for i := 0; digit != 0; i++ {
				if digit < len(base) {
					digitality = append(digitality, rune(base[digit]))
					if minus == 1 {
						result += "-"
					}
					for j := len(digitality) - 1; j >= 0; j-- {
						result += string(digitality[j])
					}
					break

				} else {
					digitx := digit % len(base)
					digitality = append(digitality, rune(base[digitx]))
					digit = digit / len(base)
				}
			}
		}
	} else {
		result += "NV"
	}

	return result
}
