package level15

import "strings"

// Level 15: 综合小题
// 输入一段文本，按下面规则生成词频：
// 1. 用 strings.Fields 按空白切词
// 2. 每个词转小写
// 3. 去掉词左右两侧的 ".,!?;:"
// 4. 忽略清理后为空的词
func NormalizeAndCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(text) {
		word = normalizeWord(word)
		if word == "" {
			continue
		}
		counts[word]++
	}
	return counts
}

func normalizeWord(word string) string {
	return strings.Trim(strings.ToLower(word), ".,!?;:")
}
