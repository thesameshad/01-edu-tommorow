package student

func IsAlpha(s string) bool {
	if len(s) < 1 {
		return true
	} else {
		for i := 0; i < len(s); i++ {
			if !((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= '0' && s[i] <= '9')) {
				return false
			}
		}
	}
	return true
}
