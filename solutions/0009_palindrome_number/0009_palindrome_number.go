package pn

import (
	"strconv"
)

func isPalindrome(x int) bool {
	val := strconv.Itoa(x)
	reversed := reverse(val)
	return val == reversed
}

func reverse(x string) string {
	runes := []rune(x)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
