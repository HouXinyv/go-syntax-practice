# go-syntax-practice（Go 语法练习）

面向「熟悉 Python、懂一些 Java/C、零 Go 基础、目标是读懂 gh 源码」的开发者的 Go 语法对照手册。

## 两个 Go 文件（可运行、可对照验证）

| 文件 | 内容 |
|---|---|
| `with-code/main.go` | **讲解版（答案）**：每个语法点是一个可运行函数，含注释 + Java/Python 对照。`go run ./with-code` 直接跑。 |
| `comments-only/main.go` | **背写版（练习）**：同结构、同签名，但函数体全部掏空为 `// TODO` 注释 + 占位。你逐个实现函数体，跑出来与讲解版一致即正确。 |

> 设计取舍：类型/接口/常量声明与函数签名作为"脚手架"保留（保证可编译 + 给出 API 契约），你要实现的是**每个函数体**——这才是 Go 语法的主体练习。若想更彻底，可把类型声明也删了自己重写。

## 验证回路（核心）

```bash
cd go-syntax-practice

# 1. 看答案的输出（基准）
go run ./with-code

# 2. 看练习版（全是 TODO）
go run ./comments-only

# 3. 实现 comments-only 里某个函数体后，重跑，对照该节输出是否一致
go run ./comments-only
```

- 实现一节 → 删掉它的 `[TODO] implement` 占位行 → `go run` 看该节输出是否与 `with-code` 一致。
- 需要新包时自行 `import`（Go 不允许未使用 import，编译报错本身也是练习）。
- 节 7（map range）/ 节 18（goroutine）输出顺序每次可能不同，属正常，看内容不看顺序。

## 覆盖范围（25 节）

1 包与模块 · 2 变量常量类型 · 3 类型转换 · 4 函数(多返回/命名返回/变参/闭包/defer) · 5 控制流(if/for/switch) · 6 切片数组 · 7 map · 8 字符串字节rune · 9 指针 · 10 结构体方法(嵌入/struct tag) · 11 接口(nil接口陷阱) · 12 类型断言与type switch · 13 错误(%w/Is/As/panic) · 14 defer专题 · 15 泛型 · 16 context · 17 goroutine/channel · 18 sync · 19 JSON tag · 20 IO · 21 HTTP+httpmock(stdlib) · 22 测试(table-driven) · 23 build tag/cgo/lint(注释) · 24 cobra · 25 gh三件套(Factory/Options+NewCmdX+runX)

每节注释里都标注了在 gh 真实源码里的对应位置（如 `pkg/cmdutil/factory.go`、`pkg/cmd/repo/list/list.go`、`slices.Contains` 在 `pkg/cmd/copilot/copilot.go`）。

## 关键概念：gh 三件套（第 25 节）

读懂 gh、写自己运维 CLI 的范本：
- **Factory**：依赖注入容器，字段多为 `func() (X, error)` 懒加载。
- **Options + NewCmdX(f, runF) + runX**：`runF func(*Options) error` 是测试钩子，传 mock 跳过真实逻辑只验 flag 解析。
- 详见 `with-code/main.go` 第 25 节，背写版 `comments-only/main.go` 第 25 节要求你凭记忆实现。

## 依赖

仅 `github.com/spf13/cobra`（gh 也用它，你的运维 CLI 也会用）。其余全标准库。

## 仓库

https://github.com/HouXinyv/go-syntax-practice
