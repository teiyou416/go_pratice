package level03

// Level 03: switch
// 把常见 HTTP 状态码转成文案：
// 200 -> "ok"
// 201 -> "created"
// 400 -> "bad request"
// 404 -> "not found"
// 500 -> "server error"
// 其他 -> "unknown"
func HTTPStatusText(code int) string {
	switch code {
	case 200:
		return "ok"
	case 400:
		return "bad request"
	case 201:
		return "created"
	case 404:
		return "not found"
	case 500:
		return "server error"
	}

	return "unknown"
}
