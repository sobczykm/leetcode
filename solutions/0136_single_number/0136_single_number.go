package sn

func singleNumber(nums []int) int {
	table := map[int]bool{}
	for _, num := range nums {
		if _, exists := table[num]; exists {
			delete(table, num)
		} else {
			table[num] = true
		}
	}
	for key := range table {
		return key
	}
	return 0
}
