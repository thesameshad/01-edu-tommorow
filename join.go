package student

func Join(strs []string, sep string) string {
	word := strs[0] + sep
	for i := 1; i < len(strs); i++ {
		if i == len(strs)-1 {
			word = word + strs[i]
		} else {
			word = word + strs[i] + sep
		}
	}
	return word
}
