package level06

// Level 06: map
// 统计 words 中每个单词出现的次数。
func CountWords(words []string) map[string]int {
	count := make(map[string]int)
	for _, word := range words {
		count[word]++
	}
	return count
}
