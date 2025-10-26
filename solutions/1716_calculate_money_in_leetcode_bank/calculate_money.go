package cmlb

func totalMoney(n int) int {
	sum := 0
	previousDay := 0
	previousMonday := 1
	for i := 0; i < n; i++ {
		if i%7 == 0 {
			previousDay = previousMonday
			sum += previousDay
			previousMonday += 1
		} else {
			previousDay += 1
			sum += previousDay
		}
	}
	return sum
}
