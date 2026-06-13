# Go 初学者闯关练习

这套练习面向刚开始学 Go 的人，目标是在 2 到 3 小时内通关 Go 的基本语法和常见语法糖。

每个关卡都是一个独立目录，目录里有：

- `exercise.go`：你要补全的代码
- `exercise_test.go`：当前关卡的测试和题目规格

## 怎么做

查看关卡：

```bash
./test list
```

测试某一关：

```bash
./test 01
./test 02
./test 12
```

测试所有关卡：

```bash
./test all
```

也可以用名字测试：

```bash
./test values
./test slice
./test goroutine-channel
./test level02
./test levels/02_if
```

注意：在 zsh/bash 里 `test` 是 shell 内置命令，所以运行项目里的脚本时要写 `./test 01`，不是 `test 01`。

## 关卡列表

```text
01  values              变量、零值、短变量声明
02  if                  if 与 early return
03  switch              switch
04  for                 for 循环
05  slice               slice
06  map                 map
07  temp-func           临时函数
08  error               多返回值与 error
09  struct-method       struct、method、pointer receiver
10  interface           interface
11  defer               defer
12  goroutine-channel   goroutine 与 channel
13  type-switch         type switch
14  closure             闭包
15  text-counter        综合词频统计
```

建议按顺序做。每关只改对应目录下的 `exercise.go`。
