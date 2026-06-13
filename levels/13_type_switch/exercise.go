package level13

import "fmt"

// Level 13: type switch
// 按传入值的动态类型返回描述：
// string -> "string:<value>"
// int -> "int:<value>"
// bool -> "bool:<value>"
// nil -> "nil"
// 其他 -> "unknown"
func Describe(v any) string {
	return ""
}

func formatDescription(kind string, value any) string {
	return fmt.Sprintf("%s:%v", kind, value)
}
