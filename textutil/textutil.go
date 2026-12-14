// Package textutil has small string helpers used by the coverage playground.
package textutil

import (
	"strings"
	"unicode"
)

// Normalize trims, lowercases and collapses whitespace.
func Normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

// Truncate keeps at most n runes. A non-positive n returns the empty string.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// Title uppercases the first rune and leaves the rest alone.
func Title(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
