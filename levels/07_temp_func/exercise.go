package level07

// Level 07: 临时函数
// 把 scores 中的每个分数规范到 0 到 100 之间，并返回新的切片。
//
// 规则：
// - 小于 0 的分数变成 0
// - 大于 100 的分数变成 100
// - 其他分数保持不变
//
// 练习目标：在这个函数内部定义一个临时函数，例如：
//
//	clamp := func(score int) int {
//		// ...
//	}
//
// 然后用这个临时函数处理每个分数。
// 不要修改传入的 scores。
func NormalizeScores(scores []int) []int {
	newArray := []int{}
	clamp := func(score int) int {
		if score > 100 {
			score = 100
		} else if score < 0 {
			score = 0
		}
		return score
	}
	for _, score := range scores {
		newArray = append(newArray, clamp(score))
	}
	return newArray
}
