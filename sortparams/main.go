package main

import (
	"os"

	"github.com/01-edu/z01"
)

func greaterASCII(a, b string) bool {
	la := len(a)
	lb := len(b)
	min := la
	if lb < min {
		min = lb
	}
	for i := 0; i < min; i++ {
		ba := a[i]
		bb := b[i]
		if ba > bb {
			return true
		}
		if ba < bb {
			return false
		}
	}
	return la > lb
}

func printLine(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func main() {
	args := os.Args[1:]
	n := len(args)
	for i := 0; i < n; i++ {
		for j := 0; j < n-1-i; j++ {
			if greaterASCII(args[j], args[j+1]) {
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}
	for _, s := range args {
		printLine(s)
	}
}
