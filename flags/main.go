package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

func sortString(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes)-1; i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[j] < runes[i] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}
	return string(runes)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		return
	}

	insertVal := ""
	order := false
	var base string
	baseSet := false

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		}
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertVal = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertVal = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			base = arg
			baseSet = true
		}
	}

	if !baseSet && insertVal == "" {
		printHelp()
		return
	}

	result := base + insertVal

	if order {
		result = sortString(result)
	}

	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
