package student

func IsSorted(f func(a, b int) int, a []int) bool {
	q := true
	q1 := true
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) < 0 {
			q = false
		}
	}
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) > 0 {
			q1 = false
		}
	}
	return q || q1
}
