package student

func Index(s string, toFind string) int {
	s_rune := []rune(s)
	tofind_rune := []rune(toFind)
	if len(s_rune) > 0 && len(tofind_rune) > 0 {
		for i := 0; i < len(s_rune); i++ {
			k := i
			for j := 0; j < len(tofind_rune); j++ {
				if s_rune[k] == tofind_rune[j] && j == len(tofind_rune)-1 {
					return i
				} else if s_rune[k] == tofind_rune[j] {
					k++
				} else {
					break
				}
			}
		}
	} else {
		return 0
	}

	return -1
}
