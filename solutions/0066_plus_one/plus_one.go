package plus_one

import (
	"math/big"
	"strconv"
)

func plusOne(digits []int) []int {
	numText := ""
	for _, d := range digits {
		numText += strconv.Itoa(d)
	}
	num := new(big.Int)
	num.SetString(numText, 10)
	num.Add(num, big.NewInt(1))

	numTextAdded := num.String()

	var answer []int
	for _, ch := range numTextAdded {
		digit, _ := strconv.Atoi(string(ch))
		answer = append(answer, digit)
	}

	return answer
}
