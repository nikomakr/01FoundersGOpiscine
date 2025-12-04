package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	vowelMap := map[rune]bool{
		'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
		'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
	}

	// Extract ALL vowels from ALL arguments
	var vowels []rune
	for _, arg := range args {
		for _, r := range arg {
			if vowelMap[r] {
				vowels = append(vowels, r)
			}
		}
	}

	// Reverse the vowels slice
	i, j := 0, len(vowels)-1
	for i < j {
		vowels[i], vowels[j] = vowels[j], vowels[i]
		i++
		j--
	}

	// Replace vowels in all arguments with reversed vowels
	idx := 0
	for ai, arg := range args {
		runes := []rune(arg)
		for ri, r := range runes {
			if vowelMap[r] {
				runes[ri] = vowels[idx]
				idx++
			}
		}

		// Print the modified argument
		for _, r := range runes {
			z01.PrintRune(r)
		}

		// Print space between arguments (but not after the last one)
		if ai != len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
