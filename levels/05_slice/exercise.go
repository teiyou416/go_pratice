package level05

// Level 05: slice
// 返回 nums 中大于 min 的数字，保持原顺序。
// 不要修改传入的 nums。
func FilterGreater(nums []int, min int) []int {
	result := []int{}
	for _, num := range nums {
		if num > min {
			result = append(result, num)
		}
	}
	return result
}
