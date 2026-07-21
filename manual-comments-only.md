# Go 语法对照手册 · 背写版（只有注释）

> 用法：照每节注释的提示，把代码默写进 ```go 块里。写完打开 `manual-with-code.md` 对照订正。
> 记不住的不是知识点，是"手没写过"。

---

## 0. 心智模型（默念）

- Go：编译型、静态类型、GC、原生并发、显式错误（无异常）、无继承（组合+接口）、无类（struct+方法）。
- 像 Java：静态类型/interface/GC/包。不像 Java：无 try/catch、无继承、首字母大小写决定可见性。
- 像 Python：`:=`、多返回值、切片。不像 Python：静态强类型、`{}` 不敏感缩进、无列表推导。

---

## 1. 包与模块

要默写：
- go.mod 写出 module + go 版本 + toolchain 三行。
- `package main` 声明；标准库单行 import；别名导入 `mypkg "path"`；点导入 `. "path"`；下划线导入 `_ "path"` 的语义。
- 写一个 main 包 + main 函数，跨包调用一个大写首字母的导出符号（如 `fmt.Println`）。
- 口述可见性规则：首字母大写=导出，小写=包内私有；`internal/` 的访问限制。

```go
// 你的实现：

```

---

## 2. 变量、常量、类型

要默写：
- 包级 `var ( ... )` 分组声明，含类型推断、只给类型（零值）、给类型。
- `const` + `iota` 枚举（Read/Write/Execute = 0/1/2）。
- `type Celsius float64` 新命名类型。
- 函数内 `:=` 短声明（含多变量 `b, c := 20, "x"`）。
- 零值表：数值0/bool false/string""/指针接口slice map nil。
- 同类型参数合并写：`func add(a, b int) int`。

```go
// 你的实现：

```

---

## 3. 基本类型与转换

要默写：
- int→float64 必须显式 `float64(i)`，写出会编译错误的隐式转换注释。
- int↔string：`strconv.Itoa` / `strconv.Atoi`（返回 值,error）。
- 字符串不能直接 `+` 数字，用 `strconv.Itoa` 或 `fmt.Sprintf`/`%d`。
- 无类型常量按上下文适配（`const x = 100; var f float64 = x`）。

```go
// 你的实现：

```

---

## 4. 函数

要默写：
- 多返回值 `(int, int)` 的 `divmod`。
- 命名返回值 `(host string, port int, err error)` + 裸 `return`。
- 变参 `func sum(nums ...int) int`，内部按切片遍历；调用时 `sum(slice...)` 展开。
- 函数类型 `type BinOp func(int,int) int` + `apply(op BinOp, a, b int)`。
- 匿名函数闭包捕获外部变量。
- defer：LIFO 顺序；defer 参数立即求值、延迟执行（写一个 `i:=1; defer 打印 i; i=99` 的例子）。

```go
// 你的实现：

```

---

## 5. 控制流

要默写：
- if 带初始化语句 `if x := f(); x > 0 { }`，x 的作用域仅 if/else。
- for 三种：C 风格、`for cond`（while）、`for {}`（无限）。
- range 三种取法：`i,v` / `_,v` / `i`。
- switch 默认不贯穿；多值合并 `case "Sat","Sun"`；无表达式 switch 作多分支 if。
- label + `break loop` 跳外层。

```go
// 你的实现：

```

---

## 6. 切片与数组

要默写：
- 数组 `[3]int{1,2,3}`，长度是类型一部分。
- 切片 `[]int{...}`；`make([]int, 3)`；`make([]int, 3, 10)`（len/cap）。
- append 追加、`append(s, slice...)` 展开追加。
- 切片表达式 `[low:high]` 左闭右开；改子切片影响原切片（共享底层数组）。
- `copy(dst, src)` 独立拷贝。
- nil 切片 vs 空切片：`var nilSlice []int`（==nil）vs `[]int{}`（!=nil），len 都是 0。

```go
// 你的实现：

```

---

## 7. map

要默写：
- `map[string]int{"a":1}` 初始化；`make(map[string]int)` 可写空 map；`var m map[string]int` 是 nil 只读不能写。
- comma-ok：`v, ok := m["key"]`，不存在则 v=零值、ok=false。
- `delete(m, "key")`。
- range map 顺序随机。
- 不能对 map value 取地址（编译错误）。

```go
// 你的实现：

```

---

## 8. 字符串、字节、rune

要默写：
- `len(s)` 是字节长度；`utf8.RuneCountInString(s)` 是字符数。
- range 字符串得 (字节下标, rune)。
- `[]byte(s)` 与 `string(b)` 转换会拷贝。
- strings 包：ToUpper/Contains/Split/Join/ReplaceAll/HasPrefix 至少写 3 个。
- 原始字符串字面量用反引号，`\n` 不转义。
- 提一句 heredoc.Doc 的作用（缩进规整成多行字符串）。

```go
// 你的实现：

```

---

## 9. 指针

要默写：
- `&` 取地址、`*` 解引用；`bump(n *int){ *n++ }`。
- 值接收者方法改不到原值；指针接收者能改。
- `new(int)` 返回 `*int` 指向零值（通常用 `&T{}` 代替）。
- nil 指针解引用 panic；写出会被注释掉的 panic 例子。

```go
// 你的实现：

```

---

## 10. 结构体与方法

要默写：
- struct 定义含 struct tag：`json:"id"`、`json:"email,omitempty"`、小写字段不导出。
- 值接收者 `func (u User) Display() string` 与指针接收者 `func (u *User) SetName(n string)`。
- 复合字面量 `{ID:1, Name:"x"}`；`&User{...}` 取地址。
- 嵌入：`type Admin struct { User; Role string }`，字段和方法被提升。
- 方法集规则：`T` 只含值方法；`*T` 含值+指针方法。

```go
// 你的实现：

```

---

## 11. 接口

要默写：
- 定义 `type Stringer interface { String() string }`。
- 两个类型（Age int / Person struct）各实现 String()，自动满足 Stringer，无需 implements。
- 接口做参数 `func describe(s Stringer)`。
- 空接口 `any`（= `interface{}`）可装任意值。
- ⚠️ nil 接口陷阱：`var p *Person; var s Stringer = p; s != nil`（接口含 type 即使 value 为 nil）。默写出这段并标注结果。

```go
// 你的实现：

```

---

## 12. 类型断言与 type switch

要默写：
- `v := i.(string)` 单返回（失败 panic）。
- `v, ok := i.(string)` 安全 comma-ok。
- type switch：`switch v := i.(type) { case string: ...; case int: ...; default: ... }`。

```go
// 你的实现：

```

---

## 13. 错误处理

要默写：
- 哨兵错误 `var ErrNotFound = errors.New("not found")`。
- 自定义错误类型 `type MyError struct{Code int; Msg string}` + `func (e *MyError) Error() string`。
- 错误包装 `fmt.Errorf("ctx: %w", err)`。
- `errors.Is(err, ErrNotFound)` 判断链中哨兵。
- `errors.As(err, &target)` 提取链中某类型。
- `if err != nil { return err }` 惯用法。
- panic + defer recover 捕获（写一个 `panic("boom")` 被 recover 的例子）。

```go
// 你的实现：

```

---

## 14. defer

要默写：
- `defer f.Close()` 资源释放。
- 多 defer 的 LIFO 顺序。
- defer 参数立即求值：`i:=1; defer fmt.Println(i); i=99`。
- defer 闭包改命名返回值：`func (err error){ if err!=nil { err = fmt.Errorf("wrapped: %w", err) } }`。

```go
// 你的实现：

```

---

## 15. 泛型

要默写：
- 泛型函数 `func Map[T any, U any](in []T, fn func(T) U) []U`。
- 自定义约束 `type Number interface { ~int | ~int64 | ~float64 }`（~T 底层类型）。
- 内置 `comparable` 约束。
- 标准库 `slices.Contains` / `slices.Equal` / `slices.MaxFunc`（gh 高频）。

```go
// 你的实现：

```

---

## 16. context

要默写：
- 惯例首参 `ctx context.Context`。
- `context.WithTimeout(ctx, d)` + `defer cancel()`。
- `context.WithCancel(ctx)` 手动取消。
- `context.WithValue(ctx, key, val)` + `ctx.Value(key)`。
- 在被调函数里 `select { case <-ctx.Done(): return ctx.Err(); case <-time.After(): return nil }`。

```go
// 你的实现：

```

---

## 17. goroutine 与 channel

要默写：
- `go func(){...}()`。
- 无缓冲 `make(chan int)`：发送阻塞到有人接收。
- 缓冲 `make(chan int, 2)`：缓冲满前不阻塞。
- `close(c)` + `for x := range c` 在关闭后退出。
- select 多路复用 + `case <-time.After(d)` 超时。
- 三个陷阱：main 退出 goroutine 即死；向已关闭 channel 发送 panic；从已关闭 channel 接收得零值。

```go
// 你的实现：

```

---

## 18. sync

要默写：
- `sync.WaitGroup`：`wg.Add(1)` / `defer wg.Done()` / `wg.Wait()`；循环里把 i 当参数传给 goroutine（避免闭包捕获错乱）。
- `sync.Mutex`：`mu.Lock()` / `mu.Unlock()` 保护共享 map。
- `sync.Once`：`once.Do(func(){...})` 只执行一次。
- `sync/atomic`：`atomic.AddInt64(&n,1)` / `atomic.LoadInt64(&n)`。

```go
// 你的实现：

```

---

## 19. struct tag 与 JSON

要默写：
- struct 带 `json:"name"` / `json:"field,omitempty"` / `json:"-"` tag。
- `json.Marshal(r)` → `[]byte`；`json.MarshalIndent(r, "", "  ")`。
- `json.Unmarshal(b, &r)`。
- 不确定结构 → `var v any; json.Unmarshal(b, &v)`。

```go
// 你的实现：

```

---

## 20. I/O

要默写：
- `strings.NewReader` + `bufio.NewReader` + `ReadString('\n')` 按行读，处理 io.EOF。
- `os.Create` + `defer f.Close()` + `WriteString`。
- `io.ReadAll(r)` 把整个 Reader 读成 []byte。
- `io.Copy(dst, src)` 流式拷贝。
- 口述 io.Reader/Writer 是统一抽象。

```go
// 你的实现：

```

---

## 21. HTTP

要默写：
- `type Client struct { HTTP *http.Client; Token string }`。
- `http.NewRequestWithContext(ctx, MethodGet, url, nil)`。
- `req.Header.Set("Authorization", "Bearer "+token)`。
- `c.HTTP.Do(req)` + `defer resp.Body.Close()` + 状态码判断 + `io.ReadAll(resp.Body)`。
- 口述 httpmock 的作用：换掉 http.Client.Transport 断言请求/返回预设响应，免真实网络。

```go
// 你的实现：

```

---

## 22. 测试

要默写：
- 文件 `xxx_test.go`，函数 `func TestXxx(t *testing.T)`。
- 表驱动：`tests := []struct{ name string; a,b,want int }{...}`，`for _, tt := range tests { t.Run(tt.name, func(t *testing.T){ ... }) }`。
- `assert.Equal(t, want, got)` 失败继续；`require.NoError(t, err)` 失败立即停。
- 口述 assert vs require 的选择：前置条件用 require，结果比对用 assert。

```go
// 你的实现：

```

---

## 23. 构建标签/cgo/generate/lint

默写要点（注释级）：
- `//go:build linux || darwin` 文件级条件编译。
- `//go:generate go run script/gen.go` 由 `go generate` 触发。
- `CGO_ENABLED=0` 纯静态交叉编译。
- `golangci-lint run ./...` 跑 `.golangci.yml` 规则；`go vet ./...` 内置检查。

```
// 你的实现（注释说明即可）：

```

---

## 24. cobra

要默写：
- 根命令 `&cobra.Command{Use, Short, Long, PersistentPreRunE, SilenceErrors:true, SilenceUsage:true}`。
- 子命令工厂 `func newCmdDeploy() *cobra.Command`：含 `RunE` + `Args: cobra.ExactArgs(1)`。
- `cmd.Flags().StringVarP(&env, "env", "e", "prod", "...")`。
- `rootCmd.AddCommand(newCmdDeploy())` + `rootCmd.Execute()`。
- 口述这些 API：AddCommand / Flags().XxxVarP / PersistentFlags / RunE / Args 校验器 / SetHelpFunc / AddGroup / Annotations / MarkDeprecated。

```go
// 你的实现：

```

---

## 25. gh 三件套

要默写（最关键，反复写）：
- 入口极薄：`main.go` 只有 `os.Exit(ghcmd.Main())`。
- Factory：struct，字段多为 `func() (X, error)` 懒加载（HttpClient/Config/IOStreams/Prompter）。
- Options + NewCmdX + runX 三件套：
  - `ListOptions` 聚合 Factory 注入 + flag 值。
  - `NewCmdList(f *cmdutil.Factory, runF func(*ListOptions) error)` 构造 cobra.Command，`opts := ListOptions{IO: f.IOStreams, ...}`，`RunE` 里校验 flag → `if runF != nil { return runF(&opts) }` → `return listRun(&opts)`。
  - `listRun(opts *ListOptions) error` 真正调 API + 打印。
- 目录约定：cmd/ 入口、pkg/ 可复用、internal/ 私有、api/ 客户端、pkg/cmd/<feature>/ 每功能一包。
- 口述 `runF` 为何是测试关键：注入 mock 跳过真实逻辑，只验 flag 解析。

```go
// 你的实现（三件套骨架）：

```

---

## 附录：fmt 动词

默写：`%v %+v %#v %d %s %t %f %x %q %p %T %% %w %[1]s` 各自含义。

---

## 自测通关标准

每节能脱离讲解版默写完整 → 真正掌握。卡壳的节回去 `go run` 跑一遍再默。全部过关后，打开 `try/cli-study/gh` 的 `pkg/cmd/repo/list/list.go`，应当一行不卡地读懂。
