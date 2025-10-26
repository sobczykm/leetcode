package lcp

func longestCommonPrefix(strs []string) string {
	lcp := ""
	for i, ch := range strs[0] {
		for _, str := range strs[1:] {
			if i >= len(str) || str[i] != byte(ch) {
				return lcp
			}
		}
		lcp += string(ch)
	}
	return lcp
}
