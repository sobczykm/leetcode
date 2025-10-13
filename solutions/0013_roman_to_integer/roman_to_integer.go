package rti

func romanToInt(s string) int {
	romanToInt := map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	num := 0
	runes := []rune(s)

	for i, ch := range runes {
		if i < len(runes)-1 && romanToInt[ch] < romanToInt[runes[i+1]] {
			num -= romanToInt[ch]
		} else {
			num += romanToInt[ch]
		}
	}

	return num
}
