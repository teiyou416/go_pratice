package level02

// Level 02: if 与 early return
// 按分数返回等级：
// score < 0 或 score > 100 返回 "invalid"
// score >= 90 返回 "A"
// score >= 80 返回 "B"
// score >= 60 返回 "C"
// 其他返回 "D"
func Grade(score int) string {
	if score < 0 || score > 100 {
		return "invalid"
	}
	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 60 {
		return "C"
	}

	return "D"
}
