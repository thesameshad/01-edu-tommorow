package student

func Compact(ptr *[]string) int {
	ptrcopy := *ptr
	count := 0
	var q []string
	for i := 0; i < len(ptrcopy); i++ {
		if ptrcopy[i] != "" {
			q = append(q, ptrcopy[i])
			count++
		}
	}
	*ptr = q
	return count
}
