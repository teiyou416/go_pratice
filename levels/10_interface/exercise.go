package level10

// Level 10: interface
type Greeter interface {
	Greet() string
}

type Person struct {
	Name string
}

// Greet 返回 "hello, <Name>"。
// 如果 Name 为空，返回 "hello, anonymous"。
func (p Person) Greet() string {
	if p.Name == "" {
		return "hello, anonymous"
	}
	return "hello, " + p.Name
}

// Welcome 调用 Greeter 的 Greet 方法，并在结果后追加 "!"。
func Welcome(g Greeter) string {
	return g.Greet() + "!"
}
