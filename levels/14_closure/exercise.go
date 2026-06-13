package level14

// Level 14: 闭包
// 返回一个函数。每次调用这个函数时，内部计数器加 step 并返回新值。
func MakeAccumulator(step int) func() int {
	count := 0
	return func() int {
		count += step
		return count
	}
}
