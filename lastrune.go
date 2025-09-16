package student

func LastRune(s string) rune {
	q := []rune(s)
	return q[len(q)-1]
}
