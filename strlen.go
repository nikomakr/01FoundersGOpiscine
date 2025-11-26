package piscine

// StrLen counts the number of runes (Unicode characters) in a string.
// Some characters (like emojis or accents) take more than one byte.
// So you cannot simply use len(s) because that counts bytes, not characters
// It returns how many characters the string contains.
func StrLen(s string) int {
    // A string in Go is made of bytes, not runes.
    // Using 'for range' automatically converts each character into a rune.
    // Each loop iteration counts exactly one rune.
    count := 0
    for range s {
        count++
    }
    return count
}
