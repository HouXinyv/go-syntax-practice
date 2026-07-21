# go-syntax-practice（Go 语法练习）

面向「熟悉 Python、懂一些 Java/C、零 Go 基础、目标是读懂 gh 源码」的开发者的 Go 语法对照手册。

## 两套按主题拆分的 Go 文件（可运行、可对照验证）

`with-code/`（讲解版=答案）与 `comments-only/`（背写版=练习）结构一一对应，各 11 个主题文件：

| 文件 | 主题 | 节 |
|---|---|---|
| `00-main.go` | 调度 + build tag 注释 | 0, 23 |
| `00-syntax-atoms.go` | **语法原子**（:=、var、func、import、点调用、注释、字符串、nil/零值） | A1-A8 |
| `01-basics.go` | 基础语法 | 1-5 |
| `02-collections.go` | 切片/map/字符串 | 6-8 |
| `03-typesystem.go` | 指针/结构体方法/接口/类型断言 | 9-12 |
| `04-errors.go` | 错误处理/defer | 13-14 |
| `05-generics.go` | 泛型 | 15 |
| `06-concurrency.go` | context/goroutine/sync | 16-18 |
| `07-io-json-http.go` | JSON/IO/HTTP+httpmock | 19-21 |
| `08-testing.go` | 测试 | 22 |
| `09-cobra-gh.go` | cobra + gh 三件套 | 24-25 |

**一定要从 `00-syntax-atoms.go` 开始**（讲 `:=` 等最小语法点），否则读 01-basics 会被符号卡住。

## with-code vs comments-only 的区别

- `with-code/NN-xxx.go`：**完整可运行代码** + 注释 + Java/Python 对照。读这份"看懂"。
- `comments-only/NN-xxx.go`：**真·只有注释**——
  - 节函数（`a01_`...`s25_`）留空壳，函数体只有一行 `// TODO` 注释，由你凭记忆填函数体；
  - 所有 类型/常量/变量/辅助函数 都以**注释提示**形式给出，由你凭记忆写出声明；
  - 唯一给定的"基础设施"：`main()`（调度）、`header()`、`section()`（标题打印）——不是练习点，无需自己写。
  - 起始状态跑出来只有 `=== 全部节演示完成 ===` 一行（全空）；你每实现一节，该节输出就出现。

## 验证回路（核心）

```bash
cd go-syntax-practice

# 1. 看基准输出（含 primer A1-A8 + 1-25 节）
go run ./with-code

# 2. 起始状态：只剩完成行（全空）
go run ./comments-only

# 3. 实现某主题文件的函数体+声明后，重跑，对照该节输出是否与 with-code 一致
go run ./comments-only
```

- **每个主题两步走**：先读 `with-code/NN-xxx.go` 看懂 → 再去 `comments-only/NN-xxx.go` 凭记忆填（函数体 + 声明）→ `go run` 对照。
- 需要新包时自行 `import`（Go 不允许未使用 import，编译报错也是练习）。
- 节 7（map range）/ 节 18（goroutine）输出顺序每次可能不同，属正常，看内容不看顺序。

## 覆盖范围

A1-A8 语法原子 · 1 包与模块 · 2 变量常量类型 · 3 类型转换 · 4 函数 · 5 控制流 · 6 切片数组 · 7 map · 8 字符串字节rune · 9 指针 · 10 结构体方法 · 11 接口 · 12 类型断言 · 13 错误 · 14 defer · 15 泛型 · 16 context · 17 goroutine/channel · 18 sync · 19 JSON tag · 20 IO · 21 HTTP+httpmock · 22 测试 · 23 build tag/cgo/lint(注释) · 24 cobra · 25 gh 三件套

每节注释标注了在 gh 真实源码里的对应位置（如 `pkg/cmdutil/factory.go`、`pkg/cmd/repo/list/list.go`、`slices.Contains` 在 `pkg/cmd/copilot/copilot.go`）。

## 关键概念：gh 三件套（第 25 节，文件 `09-cobra-gh.go`）

读懂 gh、写自己运维 CLI 的范本：
- **Factory**：依赖注入容器，字段多为 `func() (X, error)` 懒加载。
- **Options + NewCmdX(f, runF) + runX**：`runF func(*Options) error` 是测试钩子，传 mock 跳过真实逻辑只验 flag 解析。

## 依赖

仅 `github.com/spf13/cobra`（gh 也用它，你的运维 CLI 也会用）。其余全标准库。

## 仓库

https://github.com/HouXinyv/go-syntax-practice
