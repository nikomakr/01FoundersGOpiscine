package main

import (
	"os"

	"github.com/01-edu/z01"
)

func atoi(s string) (int, bool) {
	if len(s) == 0 {
		return -1, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return -1, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

func main() {
	args := os.Args[1:]
	upper := false
	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}
	printed := false
	for _, a := range args {
		n, ok := atoi(a)
		if !ok || n < 1 || n > 26 {
			z01.PrintRune(' ')
			printed = true
			continue
		}
		if upper {
			z01.PrintRune(rune('A' + n - 1))
		} else {
			z01.PrintRune(rune('a' + n - 1))
		}
		printed = true
	}
	if printed {
		z01.PrintRune('\n')
	}
}
