package rti

import "fmt"

func romanToInt(s string) int {
	romanToInt := map[string]int{
		"I": 1,
		"V": 5,
		"X": 10,
		"L": 50,
		"C": 100,
		"D": 500,
		"M": 1000,
	}
	fmt.Println(romanToInt)

	for _, ch := range s {
		fmt.Printf("character %c ", ch)
	}

	return 0
}
