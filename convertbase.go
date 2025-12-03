package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	if nbr == "" {
		return ""
	}

	baseFromLen := len(baseFrom)
	baseToLen := len(baseTo)

	decimal := 0
	power := 1

	for i := len(nbr) - 1; i >= 0; i-- {
		digit := -1
		for j := 0; j < baseFromLen; j++ {
			if nbr[i] == baseFrom[j] {
				digit = j
				break
			}
		}
		if digit == -1 {
			return ""
		}
		decimal += digit * power
		power *= baseFromLen
	}

	if decimal == 0 {
		return string(baseTo[0])
	}

	result := ""
	for decimal > 0 {
		remainder := decimal % baseToLen
		result = string(baseTo[remainder]) + result
		decimal /= baseToLen
	}

	return result
}
