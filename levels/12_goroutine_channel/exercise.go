package level12

// Level 12: goroutine 与 channel
//
// 这一关开始接触 Go 的并发。你可以先把 goroutine 暂时理解成
// “由 Go 运行时管理的轻量级线程”：它可以和当前函数同时往前执行。
//
// 目标：
// 给定 nums，计算每个数字的平方，并返回这些平方数的总和。
// 例如 []int{1, 2, 3} 的平方分别是 1、4、9，总和是 14。
//
// 建议按下面的顺序思考：
//
// 1. 先想顺序版本：
//   - 遍历 nums
//   - 对每个 n 计算 n * n
//   - 累加到 sum
//
// 2. 再把“计算一个数字的平方”放进 goroutine：
//   - 对每个 n 启动一个 goroutine
//   - 每个 goroutine 只负责计算自己的 n * n
//
// 3. goroutine 不能直接把结果 return 给 SumSquares：
//   - goroutine 的结果需要通过 channel 传回来
//   - 可以创建一个 chan int
//   - 每个 goroutine 把平方结果发送到 channel
//
// 4. 主函数再从 channel 里接收结果：
//   - nums 里有几个数字，就需要接收几次
//   - 每接收到一个平方数，就累加到 sum
//   - 最后返回 sum
//
// 小提示：
//   - nil 或空 slice 都没有数字要计算，结果应该是 0。
//   - 写 goroutine 时，注意把循环变量作为参数传进去，避免多个 goroutine
//     共用同一个循环变量造成结果混乱。
//   - channel 可以先用无缓冲 channel：ch := make(chan int)。
//   - 这道题也可以先用顺序写法通过测试，再尝试改成 goroutine + channel。
func SumSquares(nums []int) int {
	ch := make(chan int)
	for _, n := range nums {
		go func(x int) {
			ch <- x * x
		}(n)
	}
	sum := 0
	for range nums {
		sum += <-ch
	}
	return sum
}
