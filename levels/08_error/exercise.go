package level08

import "errors"

var errDivideByZero = errors.New("divide by zero")

// Level 08: 多返回值与 error
// 安全除法：
// 第一个返回值是 numerator / denominator 的结果。
// 第二个返回值是错误；没有错误时返回 nil。
// 当denominator 为 0 时不能做除法，返回 0 和 errDivideByZero。
// 否则返回第一个返回值和 nil。
func SafeDivide(numerator, denominator int) (int, error) {
	if denominator == 0 {
		return 0, errDivideByZero
	}
	return numerator / denominator, nil
}
