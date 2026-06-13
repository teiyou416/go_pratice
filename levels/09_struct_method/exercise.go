package level09

// Level 09: struct、method、pointer receiver
type Counter struct {
	Value int
}

// Inc 把计数器加 1，并返回加完后的值。
func (c *Counter) Inc() int {
	return 0
}

// Add 把计数器增加 delta，并返回加完后的值。
func (c *Counter) Add(delta int) int {
	return 0
}
