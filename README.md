# go-syntax-practice（Go 语法练习）

面向「熟悉 Python、懂一些 Java/C、零 Go 基础、目标是读懂 gh 源码」的开发者的 Go 语法对照手册。

## 两套按主题拆分的 Go 文件（可运行、可对照验证）

`with-code/`（讲解版=答案）与 `comments-only/`（背写版=练习）结构一一对应，各 10 个主题文件：

| 文件 | 主题 | 节 |
|---|---|---|
| `00-main.go` | 调度 + build tag 注释 | 0, 23 |
| `01-basics.go` | 基础语法 | 1-5 |
| `02-collections.go` | 切片/map/字符串 | 6-8 |
| `03-typesystem.go` | 指针/结构体方法/接口/类型断言 | 9-12 |
| `04-errors.go` | 错误处理/defer | 13-14 |
| `05-generics.go` | 泛型 | 15 |
| `06-concurrency.go` | context/goroutine/sync | 16-18 |
| `07-io-json-http.go` | JSON/IO/HTTP+httpmock | 19-21 |
| `08-testing.go` | 测试 | 22 |
| `09-cobra-gh.go` | cobra + gh 三件套 | 24-25 |

- `with-code/NN-xxx.go`：完整可运行代码 + 注释 + Java/Python 对照。
- `comments-only/NN-xxx.go`：同文件、同签名，**函数体掏空为 `// TODO` + `[TODO] implement` 占位**；保留类型/常量/签名作脚手架保证可编译。
- 每个文件只 import 自己用到的包（更清爽）。

## 验证回路（核心）

```bash
cd go-syntax-practice

go run ./with-code        # 基准输出（全绿）
go run ./comments-only    # 当前全是 [TODO]

# 实现某主题文件的函数体后，重跑，对照该节输出是否与 with-code 一致
go run ./comments-only
```

- 建议按主题文件逐个攻克：打开 `comments-only/01-basics.go`，实现里面所有 `// TODO` 函数体 → `go run` → 对照 `with-code/01-basics.go` 的输出 → 过关再换下一个主题文件。
- 需要新包时自行 `import`（Go 不允许未使用 import，编译报错本身也是练习）。
- 节 7（map range）/ 节 18（goroutine）输出顺序每次可能不同，属正常，看内容不看顺序。

## 设计取舍

类型/接口/常量声明与函数签名作为"脚手架"保留（保证可编译 + 给出 API 契约），你要实现的是**每个函数体**——这才是 Go 语法主体。若想更彻底，可把类型声明也删了自己重写。

## 覆盖范围（25 节）

1 包与模块 · 2 变量常量类型 · 3 类型转换 · 4 函数 · 5 控制流 · 6 切片数组 · 7 map · 8 字符串字节rune · 9 指针 · 10 结构体方法 · 11 接口 · 12 类型断言 · 13 错误 · 14 defer · 15 泛型 · 16 context · 17 goroutine/channel · 18 sync · 19 JSON tag · 20 IO · 21 HTTP+httpmock · 22 测试 · 23 build tag/cgo/lint(注释) · 24 cobra · 25 gh 三件套

每节注释标注了在 gh 真实源码里的对应位置（如 `pkg/cmdutil/factory.go`、`pkg/cmd/repo/list/list.go`、`slices.Contains` 在 `pkg/cmd/copilot/copilot.go`）。

## 关键概念：gh 三件套（第 25 节，文件 `09-cobra-gh.go`）

读懂 gh、写自己运维 CLI 的范本：
- **Factory**：依赖注入容器，字段多为 `func() (X, error)` 懒加载。
- **Options + NewCmdX(f, runF) + runX**：`runF func(*Options) error` 是测试钩子，传 mock 跳过真实逻辑只验 flag 解析。

## 依赖

仅 `github.com/spf13/cobra`（gh 也用它，你的运维 CLI 也会用）。其余全标准库。

## 仓库

https://github.com/HouXinyv/go-syntax-practice
