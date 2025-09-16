package student

func AlphaCount(s string) int {
	count := 0
	q := []rune(s)
	for i := 0; i < len(q); i++ {
		if (q[i] >= 'A' && q[i] <= 'Z') || (q[i] >= 'a' && q[i] <= 'z') {
			count++
		}
	}
	return count
}
