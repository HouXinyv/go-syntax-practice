# go-syntax-practice（Go 语法练习）

面向「Java/Python 背景、零 Go 基础、目标是读懂 gh 源码」的开发者的 Go 语法对照手册。

## 两份文件

| 文件 | 用途 |
|---|---|
| `manual-with-code.md` | **讲解版**：每个语法点 = 概念说明 + Java/Python 对照 + 可运行代码 + 行内注释 + 「在 gh 里长这样」真实出处。读这份。 |
| `manual-comments-only.md` | **背写版**：和讲解版结构一致，但代码块被掏空、只留注释提示。你照着注释默写代码，写完对照讲解版订正。 |

## 怎么用

1. 先通读 `manual-with-code.md`，遇到不熟的点在本地 `go run` / `go test` 跑一遍。
2. 打开 `manual-comments-only.md`，按节默写，写完贴回讲解版比对。
3. 全部默写过关后，回去看 `try/cli-study/gh` 源码，应当畅通无阻。

## 仓库已上传 GitHub

- 用你本地已登录的 `gh` CLI（账号 `HouXinyv`）创建并推送。
- 拉取：`git clone https://github.com/HouXinyv/go-syntax-practice.git`

## 覆盖范围（目录）

包与模块 → 变量常量类型 → 基本类型转换 → 函数 → 控制流 → 切片/数组 → map → 字符串/字节/rune → 指针 → 结构体与方法 → 接口 → 类型断言与 type switch → 错误处理 → defer → 泛型 → context → goroutine 与 channel → sync → struct tag 与 JSON → I/O → HTTP 与 httpmock → 测试(table-driven + testify) → build tag/cgo/lint → cobra 命令模式 → gh 架构模式(Factory/Options/runF/三件套)。
