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
	switch x := v.(type) {
	case string:
		return formatDescription("string", x)
	case int:
		return formatDescription("int", x)
	case bool:
		return formatDescription("bool", x)
	case nil:
		return "nil"
	default:
		return "unknown"
	}
}

func formatDescription(kind string, value any) string {
	return fmt.Sprintf("%s:%v", kind, value)
}
