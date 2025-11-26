package piscine

// BasicAtoi converts a numeric string (only digits, no signs), ASCII TO Integer.
// If the string is not valid, it should return 0.
// 		In this exercise, only valid digit strings will be tested.
func BasicAtoi(s string) int {
	result := 0

	// Loop through each character in the string
	for _, char := range s {
		// Convert the rune '0'..'9' to its integer value 0..9
		digit := int(char - '0') // Subtracting runes subtracts their numeric values
									// i.e. For 7 (as number), which has ASCII Dec position 55 is 55 - 48 = 7 
		// Shift previous digits to the left (×10) and add the new digit
		result = result*10 + digit
	}

	return result
}
