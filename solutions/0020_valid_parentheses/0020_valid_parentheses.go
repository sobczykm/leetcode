package vp

func isValid(s string) bool {
	p := map[rune]rune{
		'(': ')',
		'{': '}',
		'[': ']',
	}
	opened := []rune{}

	for _, v := range s {
		_, isOpening := p[v]
		if isOpening {
			opened = append(opened, v)
		} else {
			if len(opened) == 0 {
				return false
			}
			lastOpened := opened[len(opened)-1]
			expectedClose := p[lastOpened]
			if expectedClose == v {
				opened = opened[:len(opened)-1]
				continue

			} else {
				return false
			}
		}
	}
	return len(opened) == 0
}
