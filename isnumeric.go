package student

func IsNumeric(s string) bool {
	if len(s) < 1 {
		return true
	} else {
		for i := 0; i < len(s); i++ {
			if !(s[i] >= '0' && s[i] <= '9') {
				return false
			}
		}
	}
	return true
}
