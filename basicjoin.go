package student

func BasicJoin(elems []string) string {
	word := elems[0]
	for i := 1; i < len(elems); i++ {
		word = word + elems[i]
	}
	return word
}
