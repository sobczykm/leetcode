package sip

func searchInsertPosition(nums []int, target int) int {
	lowIndex := 0
	highIndex := len(nums)

	for lowIndex < highIndex {
		mid := (lowIndex + highIndex) / 2
		if nums[mid] < target {
			lowIndex = mid + 1
		} else {
			highIndex = mid
		}
	}
	return lowIndex
}
