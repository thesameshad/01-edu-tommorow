package student

func MakeRange(min, max int) []int {
	var array []int

	if min < max {
		array = make([]int, max-min)
		for i := 0; i < max-min; i++ {
			array[i] = min + i
		}
	}

	return array
}
