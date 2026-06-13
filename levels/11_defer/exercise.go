package level11

// Level 11: defer
// 模拟使用一个需要关闭的资源，并返回执行步骤。
//
// 规则：
// - 函数开始时先记录 "open"
// - 如果 allowed 为 false，记录 "denied" 后直接返回
// - 如果 allowed 为 true，记录 "read" 后返回
// - 只要已经 "open"，返回前都必须记录 "close"
//
// 练习目标：使用 defer 安排关闭逻辑，让正常返回和提前返回都会执行清理。
// 提示：先在函数内部创建 steps，再用 defer 在返回前追加 "close"。
func UseResource(allowed bool) []string {
	steps := []string{}
	func() {
		steps = append(steps, "open")
		defer func() {
			steps = append(steps, "close")
		}()
		if !allowed {
			steps = append(steps, "denied")
			return
		}
		steps = append(steps, "read")
	}()
	return steps
}
