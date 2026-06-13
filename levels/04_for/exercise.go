package level04

// Level 04: for
// 返回从 1 到 n（包含 n）所有偶数的和。
// n <= 0 时返回 0。
func SumEven(n int) int {
	sum := 0
	if n <= 0 {
		return 0
	}
	for i := 1; i <= n; i++ {
		if i%2 == 0 {
			sum += i
		}
	}
	return sum
}
