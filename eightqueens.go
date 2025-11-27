package main

import "github.com/01-edu/z01"

func EightQueens() {
	var board [8]int
	solve(board, 0)
}

func solve(board [8]int, col int) {
	if col == 8 {
		printBoard(board)
		return
	}
	for row := 1; row <= 8; row++ {
		if isSafe(board, col, row) {
			board[col] = row
			solve(board, col+1)
		}
	}
}

func isSafe(board [8]int, col, row int) bool {
	for c := 0; c < col; c++ {
		r := board[c]
		if r == row || (r-row == c-col) || (row-r == c-col) {
			return false
		}
	}
	return true
}

func printBoard(board [8]int) {
	for i := 0; i < 8; i++ {
		z01.PrintRune(rune(board[i] + '0'))
	}
	z01.PrintRune('\n')
}

// CountEightQueens calculates the total number of 8-queen solutions
// func CountEightQueens() int {
// 	var board [8]int
// 	var count int
// 	countSolutions(board, 0, &count)
// 	return count
// }

// recursive helper to count solutions without printing
// func countSolutions(board [8]int, col int, count *int) {
// 	if col == 8 {
// 		*count++
// 		return
// 	}
// 	for row := 1; row <= 8; row++ {
// 		if isSafe(board, col, row) {
// 			board[col] = row
// 			countSolutions(board, col+1, count)
// 		}
// 	}
// }

// helper to print multi-digit numbers using z01.PrintRune
func printNumber(n int) {
	if n >= 10 {
		printNumber(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}

// func main() {
// 	EightQueens()

// 	total := CountEightQueens()
// 	printNumber(total)
// 	z01.PrintRune('\n')
// }
