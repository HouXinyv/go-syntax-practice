# Go 语法对照手册 · 讲解版（代码 + 注释）

> 读者画像：Java/Python 老手，零 Go 基础，目标读懂 `github.com/cli/cli`（gh）源码。
> 用法：每节先看概念与对照，再把代码 `go run` 跑一遍，最后看「在 gh 里」对照真实源码。

---

## 0. 一句话建立心智模型

- Go = 编译型、静态类型、有 GC、原生并发（goroutine/channel）、显式错误（无异常）、无继承（用组合+接口）、无类（用 struct+方法）。
- 最像 Java 的地方：静态类型、interface、GC、包。最不像 Java 的地方：没有 try/catch（错误是返回值）、没有继承、没有泛型通配符、首字母大小写决定可见性。
- 最像 Python 的地方：`:=` 短声明像动态感、多返回值、切片像 list。最不像 Python 的地方：静态类型、强类型转换、`{}` 缩进不敏感、没有列表推导式（但有切片操作）。

---

## 1. 包与模块（package / module）

**概念**：`module`（go.mod 定义）是依赖/版本的根；`package` 是同目录下文件的分组；`package main` + `func main()` 才是可执行入口。

**Java 对照**：module ≈ Maven artifact，package ≈ Java package（但 Go 一个目录只能一个 package），`main` ≈ 含 `public static void main` 的主类。

```go
// go.mod 文件内容（定义一个 module，相当于 pom.xml 的 groupId+版本）：
//   module go-syntax-practice
//   go 1.26.0
//   toolchain go1.26.5

package main // 声明本文件属于 main 包；每个 .go 文件第一行非注释必须是 package 声明

import (
	"fmt"                    // 标准库：单行导入
	"strings"                // 标准库
	"strconv"                // 标准库
	mypkg "go-syntax-practice/util" // 给导入路径起别名 mypkg（gh 里常见：api 别名 ghAPI）
	. "strconv"              // 点导入：直接用包内符号，省前缀（少用，易污染）
	_ "net/http/pprof"       // 下划线导入：只执行包的 init()，不引用符号（注册副作用）
)

// 可见性规则（Go 独有，没有 public/private 关键字）：
//   首字母大写 = 导出（公开），如 fmt.Println、strings.ToUpper
//   首字母小写 = 包内私有，如 myHelper
//   internal/ 目录下的包只能被其父目录树内导入（gh 里 internal/ 就是这个语义）

func main() { // main 包里的 main 函数 = 程序入口
	fmt.Println(strings.ToUpper("hi")) // 跨包调用必须用大写首字母的导出符号
	_ = mypkg
	_ = Itoa(42) // 点导入了 strconv，可直接用 Itoa（不推荐，这里仅为演示）
}
```

**在 gh 里**：`cmd/gh/main.go` 只有 `os.Exit(ghcmd.Main())`；`internal/` 下的包只能被 gh 自己导入；`pkg/cmdutil/factory.go` 是 `package cmdutil`，导出 `Factory` 结构体（大写）。

---

## 2. 变量、常量、类型声明

**Java 对照**：`var x int` ≈ `int x;`；`const Pi = 3.14` ≈ `static final`；`:=` 是 Python 式的简洁推断。**Python 对照**：`:=` 像 `x = 1` 的推断感，但必须至少有一个左值是新变量。

```go
package main

import "fmt"

// var 可以在包级声明（函数外只能用 var/const/type/func 声明，不能用 :=）
var (
	host    = "api.github.com" // 推断为 string
	timeout = 30               // 推断为 int
	verbose bool               // 只给类型，零值 false
)

// const：编译期常量；可以用 iota 做枚举
const (
	Read   = iota // 0
	Write        // 1，重复上一行表达式
	Execute      // 2
)

// type：给类型起别名或定义新命名类型
type Celsius float64 // 新命名类型，和 float64 不同类型，需显式转换

func main() {
	// 短变量声明 :=，只能在函数内用；左值至少一个是新变量
	a := 10            // 推断 int
	b, c := 20, "x"    // 多变量同时声明
	x := add(a, b)     // 接收函数返回值
	fmt.Println(a, b, c, x, host, timeout, verbose)

	// 零值（Go 没有 undefined）：
	//   数值 0, bool false, string "", 指针/接口/slice/map/chan/func 都是 nil
	var s string
	var p *int
	fmt.Println(s == "", p == nil) // true true
}

func add(a, b int) int { // 同类型参数可合并写，连续相同类型时省略前面
	return a + b
}
```

**在 gh 里**：`internal/ghcmd/cmd.go` 用 `const exitOK exitCode = 0` 定义退出码；`pkg/cmd/repo/list/list.go` 用 `var defaultFields = []string{...}`。

---

## 3. 基本类型与转换（无隐式转换）

**关键**：Go 不会把 `int` 隐式转成 `int64` 或 `float64`，必须显式 `T(v)`。这是和 Java 类似但更严格的地方。

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	var i int = 42
	// var f float64 = i   // 编译错误：不能隐式转换
	f := float64(i)            // 显式转换
	var n int64 = 100
	_ = n
	s := strconv.Itoa(i)       // int -> string，得到 "42"
	num, err := strconv.Atoi("07") // string -> int，返回 (值, 错误)
	fmt.Println(f, s, num, err)

	// 字符串和数字不能直接 + 拼接数字
	// fmt.Println("n=" + i)  // 编译错误
	fmt.Println("n=" + strconv.Itoa(i)) // 正确
	fmt.Printf("n=%d\n", i)              // 格式化更常用

	// 常量是无类型字面量，按上下文自动适配（少数例外）
	const x = 100  // 无类型常量
	var f2 float64 = x  // OK，常量按需适配
	_ = f2
}
```

**在 gh 里**：`internal/text` 大量做 string/int/duration 的格式化与转换。

---

## 4. 函数（多返回值、命名返回、defer、闭包、变参）

**Java 对照**：Go 函数是一等值（可赋值/传参/返回），像 Python。多返回值是原生语法。`defer` 是 Java 的 try-with-resources 的延迟版本。

```go
package main

import "fmt"

// 1) 多返回值：Go 惯例是 (result, error)
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// 2) 命名返回值：返回变量已声明，return 可裸写；多用于文档化
func parseHost(s string) (host string, port int, err error) {
	host = s            // 命名返回值直接赋值
	port = 443
	return              // 裸 return，返回当前 host/port/err
}

// 3) 变参函数：参数个数可变，内部是切片
func sum(nums ...int) int {
	total := 0
	for _, n := range nums { // range 返回 (index, value)，_ 丢弃 index
		total += n
	}
	return total
}

// 4) 函数作为值和类型
type BinOp func(int, int) int // 自定义函数类型

func apply(op BinOp, a, b int) int { return op(a, b) }

func main() {
	q, r := divmod(17, 5)
	fmt.Println(q, r)

	// 调用变参：逐个传，或用 slice... 展平
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum([]int{4, 5, 6}...))

	// 匿名函数 + 闭包：捕获外部变量
	base := 10
	add := func(x int) int { return x + base } // 闭包捕获 base
	fmt.Println(add(5)) // 15

	// 函数作值传递
	mul := func(a, b int) int { return a * b }
	fmt.Println(apply(mul, 3, 4))

	// defer：LIFO，函数返回前执行，常用于资源释放
	defer fmt.Println("最后执行")  // 第3个执行
	defer fmt.Println("倒数第二")  // 第2个执行
	fmt.Println("最先执行")        // 第1个执行

	// defer 闭包：参数立即求值，但延迟执行
	i := 1
	defer fmt.Println("defer i =", i) // 打印 1（参数此刻求值）
	i = 99
	fmt.Println("now i =", i) // 99

	_, _ = parseHost("x")
}
```

**在 gh 里**：`pkg/cmdutil/factory.go` 里 `Config func() (gh.Config, error)` —— 把函数当字段存，延迟构造（懒加载）。`pkg/cmd/repo/list/list.go` 里 `runF func(*ListOptions) error` —— 把整个 run 函数当参数注入，方便测试替换。

---

## 5. 控制流（if / for / switch）

**Java/Python 对照**：Go 只有 `for`（没有 while/do-while），`switch` 默认不贯穿（不写 break 也不会掉到下一 case）。if/for/switch 都支持「初始化语句」。

```go
package main

import "fmt"

func main() {
	// if 带初始化语句（Java 的 try-with 风味）
	if x := compute(); x > 0 { // x 只在 if/else 块内可见
		fmt.Println("正", x)
	} else {
		fmt.Println("非正", x)
	}

	// for 三种形态
	for i := 0; i < 3; i++ { // C 风格
		fmt.Println(i)
	}
	n := 0
	for n < 3 { // while 语义
		n++
	}
	for { // 无限循环，靠 break 跳出
		break
	}

	// range：遍历 slice/array/map/string/channel
	items := []string{"a", "b", "c"}
	for idx, v := range items { // idx, value
		fmt.Println(idx, v)
	}
	for _, v := range items { // 只想要值，丢掉 index
		fmt.Println(v)
	}
	for i := range items { // 只想要 index
		_ = i
	}

	// switch：默认不贯穿
	switch day := "Sat"; day {
	case "Sat", "Sun": // 多值合并
		fmt.Println("周末")
	default:
		fmt.Println("工作日")
	}

	// 无表达式 switch = 多分支 if 的整洁写法
	switch {
	case 1 > 2:
		fmt.Println("不会到这")
	default:
		fmt.Println("else 分支")
	}

	// break/continue：作用于最内层 for；跳外层用 label（少用）
loop:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				break loop // 直接跳出外层
			}
		}
	}
}

func compute() int { return 5 }
```

**在 gh 里**：`pkg/cmd/repo/list/list.go` 的 `RunE` 闭包里大量 if + flag 校验；range 遍历结果切片打印表格。

---

## 6. 切片（slice）与数组

**最常用的复合类型**。**Java 对照**：slice ≈ ArrayList（动态数组）。**Python 对照**：slice 像 list，但元素类型固定。核心概念：`len`（长度）、`cap`（容量）、底层数组共享。

```go
package main

import "fmt"

func main() {
	// 数组：长度是类型的一部分，[3]int != [4]int；很少直接用数组
	var arr [3]int = [3]int{1, 2, 3}

	// 切片：动态长度，更常用
	s := []int{1, 2, 3}
	t := make([]int, 3)       // len=3, cap=3，零值
	u := make([]int, 3, 10)   // len=3, cap=10
	fmt.Println(arr, s, t, u)

	// append：返回新切片（可能扩容、换底层数组）
	s = append(s, 4, 5)
	s = append(s, []int{6, 7}...) // 展开另一个切片追加

	// 切片表达式 [low:high]，左闭右开
	sub := s[1:4] // 索引1..3
	fmt.Println(sub)

	// cap 与共享：sub 仍指向 s 的底层数组，改 sub 可能影响 s
	sub[0] = 99 // s[1] 也变 99
	fmt.Println(s)

	// copy：独立拷贝，避免共享
	dst := make([]int, len(sub))
	copy(dst, sub)

	// nil 切片 vs 空切片
	var nilSlice []int            // nilSlice == nil，len=0
	empty := []int{}              // 非 nil，len=0
	fmt.Println(nilSlice == nil, empty == nil, len(nilSlice), len(empty))

	// 遍历
	for i, v := range s {
		fmt.Println(i, v)
	}

	// 三索引切片 [low:high:max] 限制 cap，用于防写穿（gh 较少用，知道即可）
	_ = s[0:2:2]
}
```

**在 gh 里**：`pkg/cmd/repo/list/list.go` 里 `cmdutil.AddJSONFlags(cmd, &opts.Exporter, api.RepositoryFields)`；`api/queries_repo.go` 解析 JSON 响应成 `[]Repository`。

---

## 7. map

**Java 对照**：map ≈ HashMap。**Python 对照**：≈ dict。**关键**：nil map 只读不能写（写要 panic），写之前用 `make`；读不存在的 key 返回零值，不报错。

```go
package main

import "fmt"

func main() {
	// 声明与初始化
	m := map[string]int{"a": 1, "b": 2}
	var m2 = make(map[string]int) // 可写的空 map
	var m3 map[string]int         // nil map，只读不能写
	m2["x"] = 9
	fmt.Println(m, m2, m3 == nil)

	// 读：comma-ok 模式判断 key 是否存在
	v, ok := m["a"]  // 存在: ok=true；不存在: v=零值, ok=false
	fmt.Println(v, ok)
	if _, ok := m["missing"]; !ok {
		fmt.Println("不存在")
	}

	// 删
	delete(m, "a")

	// 遍历：顺序随机！不能依赖
	for k, v := range m {
		fmt.Println(k, v)
	}

	// 不能对 map 的 value 取地址（map 内部会重哈希搬移）
	// _ = &m["a"] // 编译错误
}
```

**在 gh 里**：cobra 的 `Annotations map[string]string`（`pkg/cmd/root/root.go` 用 `Annotations: map[string]string{"versionInfo": ...}`）。

---

## 8. 字符串、字节、rune

**Python 对照**：Go 字符串是**不可变字节序列**（不是 rune 序列）。`[]byte` 转换会拷贝。`range` 字符串按 UTF-8 解码出 rune。

```go
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "Hello, 世界"
	fmt.Println(len(s)) // 13（字节长度，不是字符数）
	fmt.Println(utf8.RuneCountInString(s)) // 9（rune/字符数）

	// 遍历：i 是字节下标，r 是 rune（int32 别名，代表一个 Unicode 码点）
	for i, r := range s {
		fmt.Printf("%d %c\n", i, r)
	}

	// string <-> []byte 转换（会拷贝底层数据）
	b := []byte(s)
	b[0] = 'h'
	s2 := string(b)
	fmt.Println(s2)

	// strings 包：最常用工具
	fmt.Println(strings.ToUpper(s))
	fmt.Println(strings.Contains(s, "世"))
	fmt.Println(strings.Split("a,b,c", ","))
	fmt.Println(strings.Join([]string{"a", "b"}, "-"))
	fmt.Println(strings.ReplaceAll("a-b-c", "-", "/"))
	fmt.Println(strings.HasPrefix("gh repo", "gh"))

	// 原始字符串字面量：反引号，不转义，可跨行
	raw := `line1
line2\n` // 这里的 \n 是字面两字符，不换行
	fmt.Println(raw)

	// heredoc：Go 标准库没有，gh 用第三方库
	// heredoc.Doc(`...`) 把缩进规整成多行字符串（gh 命令的 Long 描述都用它）
}
```

**在 gh 里**：`pkg/cmd/repo/list/list.go` `Long: heredoc.Docf(\`...\`, \`\``) —— 注意 heredoc.Docf 的 `%[1]s` 是 heredoc 自定义占位符。

---

## 9. 指针

**Java 对照**：Java 引用类似指针但不能算术运算；Go 指针可取地址、可解引用，但**不能做算术运算**（安全）。**Python 对照**：无对应，可忽略此概念。**核心**：方法用指针接收者才能修改原值；nil 指针解引用会 panic。

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) IncVal()  { c.n++ }      // 值接收者：改的是副本，原值不变
func (c *Counter) IncPtr() { c.n++ }      // 指针接收者：改的是原值

func bump(n *int) { *n++ } // 通过指针修改外部变量

func main() {
	x := 10
	bump(&x) // & 取地址
	fmt.Println(x) // 11

	c := Counter{}
	c.IncVal() // 副本，c.n 仍是 0
	c.IncPtr() // 指针，c.n 变 1
	fmt.Println(c.n)

	// new：分配并返回指针（少用，通常用 &T{} 代替）
	p := new(int) // *int，指向 0
	*p = 42
	fmt.Println(*p)

	// nil 指针解引用 panic
	var np *int
	// fmt.Println(*np) // panic: runtime error: invalid memory address
	_ = np
}
```

**在 gh 里**：`NewCmdList(f *cmdutil.Factory, ...)` 的 `*Factory`、`*cobra.Command`、`*ListOptions` 几乎都是指针——避免拷贝大结构体、且能修改状态。

---

## 10. 结构体与方法（组合优先于继承）

**Java 对照**：struct ≈ POJO/DTO，方法 ≈ 类的实例方法（但 Go 把方法和数据分开定义）。**没有继承**，用**嵌入（embedding）**实现类似效果——匿名字段，方法被提升。

```go
package main

import "fmt"

// struct 定义
type User struct {
	ID   int    `json:"id"`        // 反引号是 struct tag，运行时用反射读，json 包据此命名
	Name string `json:"name"`
	Email string `json:"email,omitempty"` // omitempty：零值时省略
	// 小写字段包外不可见，json 也不导出
	password string
}

// 值接收者方法：只读，改不到原值
func (u User) Display() string { return u.Name }

// 指针接收者方法：可改原值；大结构体优先用指针接收者
func (u *User) SetName(n string) { u.Name = n }

// 嵌入（embedding）：匿名字段，实现"组合复用"
type Admin struct {
	User           // 匿名嵌入：Admin 直接拥有 User 的字段和方法（提升）
	Role string
}

func main() {
	// 复合字面量构造
	u := User{ID: 1, Name: "miao", Email: "x@y.com"}
	u.SetName("Miao")        // 指针方法在值上可直接调（Go 自动取址）
	fmt.Println(u.Display())

	// new 返回指针
	p := &User{ID: 2, Name: "p"} // & 取结构体地址
	p.SetName("P")
	fmt.Println(p)

	// 嵌入：Admin 可直接访问 User 的字段/方法
	a := Admin{User: User{ID: 3, Name: "admin"}, Role: "root"}
	fmt.Println(a.Name, a.Display(), a.Role) // Name 和 Display 被提升
	a.SetName("admin2")                      // 指针方法也被提升
	fmt.Println(a.Name)
}
```

**方法集规则**（重要）：
- 值类型 `T` 的方法集 = 所有 `T` 接收者方法。
- 指针类型 `*T` 的方法集 = `T` + `*T` 所有方法。
- 所以「接口」若要求 `*T` 的方法，只有 `*T` 满足，值 `T` 不满足（见下节）。

**在 gh 里**：`pkg/cmdutil/factory.go` 的 `Factory` 是纯 struct + 字段；`pkg/cmd/repo/list/list.go` 的 `ListOptions` struct 聚合 flag + 依赖。嵌入：`pkg/cmd/root/root.go` 的 `AuthError struct{ err error }`。

---

## 11. 接口（隐式实现、空接口、nil 接口陷阱）

**Go 接口最特别**：不写 `implements`，只要类型实现了接口要求的所有方法，就自动满足该接口（鸭子类型，但静态检查）。**Java 对照**：interface + 隐式 implements。

```go
package main

import "fmt"

// 接口定义：只有方法签名
type Stringer interface {
	String() string
}

type Age int
func (a Age) String() string { return fmt.Sprintf("%d years", a) } // Age 自动满足 Stringer

type Person struct{ Name string }
func (p Person) String() string { return "Person(" + p.Name + ")" } // Person 也满足 Stringer

// 接口做参数：任何满足 Stringer 的类型都能传
func describe(s Stringer) { fmt.Println(s.String()) }

func main() {
	describe(Age(18))
	describe(Person{"miao"})

	// 空接口 interface{}（Go 1.18+ 别名 any）：任何类型都满足
	var anything any
	anything = 42
	anything = "hi"
	fmt.Println(anything)

	// ⚠️ nil 接口陷阱：接口 = (type, value) 两元组
	// 一个接口"非 nil"，即使其 value 是 nil
	var s Stringer          // nil 接口：type=nil, value=nil
	var p *Person           // p == nil
	s = p                   // 接口现在 (type=*Person, value=nil)，s != nil！
	fmt.Println(s == nil)   // false ← 经典坑
	// 比较时：要么显式判 p == nil，要么返回具体类型而非接口
}
```

**接口嵌入**（组合接口）：

```go
type ReadWriter interface {  // 由两个接口组合
	Reader
	Writer
}
```

**在 gh 里**：`pkg/cmdutil/factory.go` 里 `Browser browser.Browser`、`Prompter prompter.Prompter` 都是接口字段——这就是 gh 可测试性的根基：测试时塞 mock 实现。`internal/prompter` 定义接口，生产用真实实现，测试用 mock。

---

## 12. 类型断言与 type switch

```go
package main

import "fmt"

func main() {
	var i any = "hello"

	// 单返回：失败 panic（少用）
	s := i.(string)
	fmt.Println(s)

	// comma-ok：安全方式
	s2, ok := i.(string) // ok=true
	n, ok2 := i.(int)   // ok2=false，n=零值
	fmt.Println(s2, ok, n, ok2)

	// type switch：按动态类型分支
	switch v := i.(type) {
	case string:
		fmt.Println("string:", v)
	case int:
		fmt.Println("int:", v)
	default:
		fmt.Println("other", v)
	}
}
```

**在 gh 里**：处理 `interface{}`/`any` 的 API 响应、错误类型判断时用。`cmdutil` 的 `errors.go` 会用 `errors.As`（本质是类型断言）。

---

## 13. 错误处理（无异常，错误是值）

**Go 哲学**：错误是普通返回值，不用 try/catch。**Java 对照**：`error` 接口 ≈ Throwable，但必须显式检查，不能"抛出后不管"。**Python 对照**：没有 raise/except，每个可能失败的调用都要 `if err != nil`。

```go
package main

import (
	"errors"
	"fmt"
)

// error 是内置接口：type error interface { Error() string }
// 任何实现了 Error() string 的类型都是 error

// 1) 哨兵错误（sentinel）：预定义错误值，用 errors.Is 比较
var ErrNotFound = errors.New("not found")

// 2) 自定义错误类型：实现 Error() 方法
type MyError struct {
	Code int
	Msg  string
}
func (e *MyError) Error() string { return fmt.Sprintf("[%d] %s", e.Code, e.Msg) }

// 3) 错误包装：fmt.Errorf 的 %w 把原错误包进新错误，保留链
func findUser(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("findUser id=%d: %w", id, ErrNotFound) // 包装
	}
	return "miao", nil
}

func main() {
	_, err := findUser(0)
	if err != nil {
		fmt.Println(err) // 打印整条链

		// errors.Is：判断链中是否有某个哨兵错误（哪怕被包了好几层）
		if errors.Is(err, ErrNotFound) {
			fmt.Println("命中 ErrNotFound")
		}

		// errors.As：把链中某个类型的错误提取到变量
		var me *MyError
		if errors.As(err, &me) {
			fmt.Println("code:", me.Code)
		}
	}

	// panic/recover：用于真正不可恢复的错误（极少用，相当于 unchecked exception）
	// defer + recover 捕获 panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered:", r)
			}
		}()
		panic("boom")
	}()
}
```

**错误处理惯用法**（gh 全工程遵守）：
- 返回 `error`，调用方必须 `if err != nil { return err }`。
- 包装上下文：`fmt.Errorf("doing X: %w", err)`，保留原错误用于 `errors.Is/As`。
- 不忽略错误：`_ = err` 是坏味道（除非确实有意）。

**在 gh 里**：`pkg/cmd/repo/fork/fork.go:166` `return fmt.Errorf("unable to determine base repository: %w", err)`；`pkg/cmdutil/errors.go` 定义 `FlagErrorf`、`SilentError`、`CancelError` 等自定义错误类型。

---

## 14. defer（延迟调用，LIFO）

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	// 典型用法：成对的获取/释放，defer 保证释放（即使中途 return/panic）
	f, err := os.Open("x.txt")
	if err != nil {
		return
	}
	defer f.Close() // 函数返回前关闭，LIFO

	// 多个 defer：后进先出
	defer fmt.Println("1st defer")
	defer fmt.Println("2nd defer") // 先打印

	// defer 的参数在 defer 语句时求值，函数体在返回时执行
	i := 1
	defer fmt.Println("i =", i) // 1（参数此刻求值）
	i = 2
	fmt.Println("now", i) // 2

	// defer 闭包能改命名返回值（常用于修改返回的 error）
	_ = f
}

// 经典模式：用 defer 改命名返回值
func doubleCheck() (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("wrapped: %w", err)
		}
	}()
	return errors.New("oops")
}
```

**在 gh 里**：HTTP 请求体 `defer resp.Body.Close()`、文件/锁的释放都用 defer。

---

## 15. 泛型（type parameters）

**Java 对照**：Go 泛型类似 Java 泛型，但约束用接口表达，无通配符 `? extends`。**Python 对照**：Go 是静态的，需声明类型参数。gh 用标准库 `slices`/`maps` 泛型包最多。

```go
package main

import (
	"fmt"
	"slices"
)

// 1) 泛型函数：类型参数 [T any]，T 是类型参数，any 是约束
func Map[T any, U any](in []T, fn func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// 2) 自定义约束：~T 表示底层类型；comparable 是内置约束（可 ==）
type Number interface {
	~int | ~int64 | ~float64 // 底层是这些类型都行（含 MyInt 这种命名类型）
}

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

type MyInt int // 命名类型，底层 int；因 ~int 也满足 Number

func main() {
	// 类型推断：通常不用显式写类型实参
	doubled := Map([]int{1, 2, 3}, func(x int) int { return x * 2 })
	fmt.Println(doubled)

	fmt.Println(Sum([]MyInt{1, 2, 3}))

	// 标准库 slices/maps（gh 高频使用）
	fmt.Println(slices.Contains([]string{"a", "b"}, "b"))
	fmt.Println(slices.Equal([]int{1, 2}, []int{1, 2}))
	_ = slices.MaxFunc
}
```

**在 gh 里**：`pkg/cmd/extension/manager.go:483` `slices.MaxFunc(exts, func(a,b *Extension) int{...})`；`pkg/cmd/copilot/copilot.go:101` `slices.Contains(ghArgs, "--help")`；`pkg/cmd/codespace/delete_test.go:326` `slices.Equal(...)`。

---

## 16. context（取消/超时/值传递，贯穿 HTTP 与并发）

**Java 对照**：类似 `Future.cancel` + ThreadLocal，但传染式贯穿调用链。**核心**：长操作都接收 `ctx context.Context`，上级取消时下级自动取消。

```go
package main

import (
	"context"
	"fmt"
	"time"
)

// 惯例：第一个参数是 ctx（即使不用也要传，保持一致性）
func doWork(ctx context.Context, name string) error {
	select {
	case <-time.After(2 * time.Second): // 模拟耗时
		fmt.Println(name, "done")
		return nil
	case <-ctx.Done(): // ctx 被取消/超时
		return ctx.Err() // 返回取消原因
	}
}

func main() {
	// WithTimeout：到点自动取消
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel() // 习惯：拿到 cancel 立刻 defer，避免泄漏
	err := doWork(ctx, "job")
	fmt.Println("err:", err) // context deadline exceeded

	// WithCancel：手动取消
	ctx2, cancel2 := context.WithCancel(context.Background())
	go doWork(ctx2, "bg")
	cancel2() // 通知取消
	time.Sleep(100 * time.Millisecond)

	// WithValue：沿链传只读值（少用，别滥用传业务参数）
	ctx3 := context.WithValue(context.Background(), "reqID", "abc-123")
	fmt.Println(ctx3.Value("reqID"))
}
```

**在 gh 里**：`internal/ghcmd/cmd.go` 用 `context.Background()` 传给 root；`api/client.go` 给 HTTP request 带上 ctx 做超时/取消；gh 命令执行全程透传 ctx。

---

## 17. goroutine 与 channel

**Go 的王牌特性**。**Java 对照**：goroutine ≈ 轻量线程（比 OS 线程便宜几个数量级），channel ≈ BlockingQueue。**Python 对照**：goroutine 不是 OS 线程，channel 是一等原语（asyncio 之外 Go 用 CSP 模型）。**口诀**：不要通过共享内存通信，而通过通信共享内存。

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	// 1) go 启动 goroutine
	go func() {
		fmt.Println("异步")
	}()

	// 2) 无缓冲 channel：发送和接收必须同时就绪（同步握手）
	ch := make(chan int)        // 无缓冲
	go func() { ch <- 42 }()   // 发送
	v := <-ch                  // 接收
	fmt.Println(v)

	// 3) 缓冲 channel：缓冲满前发送不阻塞
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2
	// buf <- 3 // 会阻塞（缓冲满）
	fmt.Println(<-buf, <-buf)

	// 4) close + range：生产者关闭后消费者 range 退出
	gen := func() chan int {
		c := make(chan int)
		go func() {
			defer close(c)          // 关闭，告知没有更多数据
			for i := 0; i < 3; i++ {
				c <- i
			}
		}()
		return c
	}
	for x := range gen() { // 通道关闭后 range 自动结束
		fmt.Println("ranged", x)
	}

	// 5) select：多路复用，谁先就绪用谁
	select {
	case <-time.After(50 * time.Millisecond):
		fmt.Println("超时分支")
	case v := <-make(chan int): // 永远不就绪
		fmt.Println(v)
	}

	time.Sleep(100 * time.Millisecond) // 等 goroutine 打印（学习用；生产用 WaitGroup）
}
```

**注意**：
- main 退出时所有 goroutine 强制结束，不等它们。
- 向已关闭 channel 发送会 panic；从关闭的 channel 接收得到零值+ok=false。
- `for range` 通道只有发送方 close 才会终止。
- 方向型 channel：`chan<- int`（只发）、`<-chan int`（只收），用于约束 API。

**在 gh 里**：并发用得克制——HTTP 请求、telemetry 异步上报、update 检查等。`internal/telemetry` 用 goroutine 后台批量上报。

---

## 18. sync（Mutex / WaitGroup / Once）

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// WaitGroup：等一组 goroutine 结束（比 sleep 正确）
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1) // 计数+1
		go func(i int) {
			defer wg.Done() // 计数-1
			fmt.Println("worker", i)
		}(i) // ⚠️ 把 i 当参数传入，否则闭包捕获的循环变量会错乱
	}
	wg.Wait() // 等到 0

	// Mutex：互斥锁
	var mu sync.Mutex
	m := map[int]int{}
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mu.Lock()
			m[i] = i * 2 // 写共享 map 必须加锁
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println(m)

	// Once：只执行一次（单例/初始化）
	var once sync.Once
	load := func() { once.Do(func() { fmt.Println("init once") }) }
	load(); load() // 只打印一次

	// atomic：原子操作（比 Mutex 轻量，适合计数器）
	var n int64
	atomic.AddInt64(&n, 1)
	fmt.Println(atomic.LoadInt64(&n))
}
```

**在 gh 里**：`internal/config`、`pkg/cmd/factory` 的懒加载常用 `sync.Once`；并发安全 map/config 用 Mutex。

---

## 19. struct tag 与 JSON

**Java 对照**：tag ≈ Jackson 注解 `@JsonProperty`。**Python 对照**：≈ pydantic 的 alias。

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Repo struct {
	Name        string `json:"name"`                  // JSON key 为 name
	NameWithOwner string `json:"nameWithOwner"`
	IsPrivate   bool   `json:"isPrivate"`
	Description string `json:"description,omitempty"` // 零值时省略
	Stars       int    `json:"stars"`
	// 小写字段不导出，json 也不序列化
	internal string `json:"-"`
}

func main() {
	r := Repo{Name: "cli", NameWithOwner: "cli/cli", IsPrivate: false, Description: "", Stars: 30000, internal: "x"}

	// Marshal：struct -> JSON bytes
	b, _ := json.Marshal(r)
	fmt.Println(string(b))
	// 因 Description 零值 + omitempty，不会出现

	// MarshalIndent：带缩进，调试好看
	b2, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(b2))

	// Unmarshal：JSON -> struct
	var got Repo
	raw := []byte(`{"name":"x","nameWithOwner":"x/x","isPrivate":true,"stars":1}`)
	if err := json.Unmarshal(raw, &got); err != nil {
		fmt.Println(err)
	}
	fmt.Printf("%+v\n", got)

	// 处理不确定结构的 JSON：先解码到 map[string]any 或 any
	var anyJSON any
	_ = json.Unmarshal([]byte(`{"a":1,"b":[2,3]}`), &anyJSON)
	fmt.Printf("%+v\n", anyJSON)
}
```

**在 gh 里**：`api/queries_repo.go` 的 `Repository` struct 全是 `json:"..."` tag；`--json` 输出靠 `cmdutil.AddJSONFlags` + `Exporter`，本质就是 Marshal 选字段。

---

## 20. I/O（io.Reader/Writer、os、bufio）

**Go 的统一抽象**：`io.Reader`/`io.Writer` 是几乎所有 I/O 的接口，文件、网络、压缩、加密都实现它。**Java 对照**：≈ InputStream/OutputStream。

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// 从字符串造 Reader
	r := strings.NewReader("hello\nworld\n")
	rd := bufio.NewReader(r) // 带缓冲，支持按行读
	for {
		line, err := rd.ReadString('\n') // 读到换行
		if err == io.EOF {
			fmt.Print(line) // 最后一行可能没换行
			break
		}
		if err != nil {
			fmt.Println(err)
			break
		}
		fmt.Print(line)
	}

	// 写文件
	f, err := os.Create("x.txt")
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString("hi")

	// io.ReadAll：把整个 Reader 读成 []byte（gh 高频）
	data, _ := io.ReadAll(strings.NewReader("abc"))
	fmt.Println(string(data))

	// Copy：Reader -> Writer 流式拷贝
	_, _ = io.Copy(os.Stdout, strings.NewReader("to stdout\n"))
}
```

**在 gh 里**：`pkg/iostreams` 把 stdout/stderr/pager 统一抽象；HTTP 响应体用 `io.ReadAll` 读取。

---

## 21. HTTP 与 httpmock

```go
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// gh 风格：自定义 Client struct，把 *http.Client 作为字段
type Client struct {
	HTTP *http.Client
	Token string
}

func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func main() {
	c := &Client{
		HTTP: &http.Client{Timeout: 10 * time.Second},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.Get(ctx, "https://api.github.com")
	fmt.Println(err)
}
```

**在 gh 里**：`api/client.go` 封装 GraphQL + REST；`api/http_client.go` 做鉴权头、重试、日志。**测试关键**：`pkg/httpmock` 提供 mock transport，把 `http.Client` 的 Transport 换掉，断言请求 URL/方法，返回预设响应——这就是 gh 不打真实网络就能测的秘诀。

---

## 22. 测试（table-driven + testify）

**Go 测试惯例**：测试文件 `xxx_test.go`，函数 `func TestXxx(t *testing.T)`。用表驱动 + 子测试。**Python 对照**：≈ pytest 的 parametrize。**Java 对照**：≈ JUnit5 参数化。gh 用 `github.com/stretchr/testify/assert`/`require`。

```go
package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 被测函数
func Add(a, b int) int { return a + b }

// 表驱动测试：gh 标准写法
func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int
		want    int
		wantErr string
	}{
		{name: "positive", a: 1, b: 2, want: 3},
		{name: "negative", a: -1, b: -2, want: -3},
		{name: "zero", a: 0, b: 0, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // 子测试，可单独跑 -run
			got := Add(tt.a, tt.b)
			assert.Equal(t, tt.want, got) // 失败继续
		})
	}
}

// assert vs require：
//   assert.X  —— 断言失败，记录，继续执行（收集多个失败）
//   require.X —— 断言失败，立即停止本测试（前置条件不满足时用）
func TestRequire(t *testing.T) {
	got, err := Add, error(nil)
	require.NoError(t, err)            // 若 err != nil，本测试立刻停
	assert.Equal(t, 3, got(1, 2))      // 要求前面成功才走到这
}

// TestMain：测试套件入口（做全局 setup/teardown）
// func TestMain(m *testing.M) { ... ; os.Exit(m.Run()) }
```

**在 gh 里**：`pkg/cmd/repo/list/list_test.go` 标准写法：构造 mock factory + runF 钩子捕获 opts → 调 NewCmdList → 断言 opts 字段 / mock HTTP 响应 / 输出。`require.NoError` 保证前置；`assert.Equal` 比对结果。

---

## 23. 构建标签、cgo、代码生成、lint

```go
//go:build linux || darwin   // 构建标签：只在 linux/darwin 编译此文件
// +build linux || darwin    // 旧语法，Go 1.17 前要双写

package main

// go:generate：go generate 时执行命令，生成代码（gh 用来生成 mock）
//go:generate go run script/gen.go

// cgo：import "C" 启用 C 互操作；gh Makefile 用 CGO_ENABLED 控制交叉编译
```

- **build tag**：文件级条件编译，gh 用于平台特定代码。
- **`//go:generate`**：`go generate ./...` 触发，gh 用它生成 mock、文档。
- **cgo**：调用 C 库；gh 交叉编译时常 `CGO_ENABLED=0` 纯静态。
- **lint**：`golangci-lint run ./...`（gh 的 `.golangci.yml` 定义规则）。
- **vet**：`go vet ./...` 内置静态检查。

**在 gh 里**：Makefile `script/build.go` 做交叉编译；`make lint` 跑 golangci-lint；`make test` 跑 `go test ./...`。

---

## 24. cobra 命令框架（读懂 gh 的关键）

gh 用 `github.com/spf13/cobra` 构建 CLI。**核心抽象**：`cobra.Command` 是一棵命令树；每个节点有 Use/Short/Long/Run/RunE + Flags + 子命令。

```go
package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// 根命令
var rootCmd = &cobra.Command{
	Use:   "ops <command> [flags]",   // 命令用法
	Short: "Ops console CLI",         // 一句话简介（--help 列表里显示）
	Long:  `Longer description...`,   // 详细说明（展开 help 时显示）
	// PersistentPreRunE：本命令及所有子命令执行前调用（gh 用它做鉴权检查）
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// 例如检查登录态
		return nil
	},
	SilenceErrors: true, // 不让 cobra 自己打印 error（gh 自己处理）
	SilenceUsage:  true, // 出错时不打印 usage（gh 自己处理）
}

// 子命令
func newCmdDeploy() *cobra.Command {
	var env string
	cmd := &cobra.Command{
		Use:   "deploy <app>",
		Short: "Promote a deployment",
		Args:  cobra.ExactArgs(1), // 参数校验器：恰好 1 个位置参数
		RunE: func(cmd *cobra.Command, args []string) error {
			// RunE 返回 error，cobra 接管退出码
			fmt.Printf("deploy %s to %s\n", args[0], env)
			return nil
		},
	}
	// 注册 flag：绑定到变量，P=简写，默认值，说明
	cmd.Flags().StringVarP(&env, "env", "e", "prod", "target environment")
	return cmd
}

func main() {
	rootCmd.AddCommand(newCmdDeploy())   // 挂子命令
	// rootCmd.Execute() 内部解析 os.Args 并路由到对应命令
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
```

**cobra 关键 API（gh 全用）**：
- `cmd.AddCommand(child)` —— 挂子命令。
- `cmd.Flags().XxxVarP(&v, "name", "n", def, "help")` —— 注册 flag，绑定变量。
- `cmd.PersistentFlags()` —— 父命令的持久 flag，子命令继承。
- `RunE func(cmd, args) error` —— 执行逻辑，返回 error。
- `Args` —— 参数校验：`ExactArgs(n)` / `MaximumNArgs(n)` / `cobra.NoArgs`。
- `cmd.SetHelpFunc(...)` / `SetUsageFunc(...)` —— 覆盖帮助（gh 大量覆盖）。
- `cmd.AddGroup(&cobra.Group{ID, Title})` —— 命令分组（gh 有 core/actions/extension 三组）。
- `cmd.Annotations` —— 任意键值元数据（gh 存 versionInfo 等）。
- `MarkDeprecated("flag", "msg")` —— 标记废弃 flag。

**在 gh 里**：`pkg/cmd/root/root.go` 的 `NewCmdRoot` 把 40 个 `NewCmdXxx(f)` 挂上去；`SilenceErrors/SilenceUsage=true` + 自定义 `printError`；`PersistentPreRunE` 做鉴权检查（`cmdutil.IsAuthCheckEnabled`）。

---

## 25. gh 架构模式（读懂源码的总纲）

把前 24 节串起来的「gh 三件套」，这是你写自己运维 CLI 的范本：

### 25.1 入口极薄

`cmd/gh/main.go` 只有一行 `os.Exit(ghcmd.Main())`，便于测试、便于 `main` 不含逻辑。

### 25.2 Factory：依赖注入容器

`pkg/cmdutil/factory.go` 的 `Factory` 是个纯 struct，字段大多是 `func() (X, error)` —— **懒加载**：用到才构造，且构造失败时返回 error 给调用方处理。这是为了测试时塞 mock，且不强制所有命令都先鉴权（`gh version` 不需要登录也能跑）。

### 25.3 Options + NewCmdX + runX（三件套）

```go
// 1) Options：聚合依赖 + flag 值
type ListOptions struct {
	HttpClient func() (*http.Client, error) // 从 Factory 注入
	Config     func() (gh.Config, error)   // 从 Factory 注入
	IO         *iostreams.IOStreams
	Limit      int    // flag 解析后存这
	Owner      string
}

// 2) NewCmdList：构造 cobra.Command，注入依赖，解析 flag，最后调 run
func NewCmdList(f *cmdutil.Factory, runF func(*ListOptions) error) *cobra.Command {
	opts := ListOptions{IO: f.IOStreams, Config: f.Config, HttpClient: f.HttpClient}
	cmd := &cobra.Command{
		Use: "list [<owner>]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			// 校验 flag、填充 opts（如把 args[0] 赋给 opts.Owner）
			if runF != nil {
				return runF(&opts) // 测试钩子：测试时传 mock runF，跳过真实逻辑
			}
			return listRun(&opts) // 正式逻辑
		},
	}
	cmd.Flags().IntVarP(&opts.Limit, "limit", "L", 30, "...")
	return cmd
}

// 3) listRun：真正干活，调 API、打印
func listRun(opts *ListOptions) error {
	client, err := opts.HttpClient() // 现在才构造 client
	if err != nil {
		return err
	}
	// 调 api 包拿到 []Repository，用 tableprinter 打印
	_ = client
	return nil
}
```

**为什么 `runF` 参数是关键**：测试 `NewCmdList` 的 flag 解析时，传一个 `runF` 捕获 `opts`，断言 `opts.Limit` 等字段，无需真实 HTTP。这就是 `pkg/cmd/repo/list/list_test.go` 的写法。整个 gh 的可测试性建立在这套约定上。

### 25.4 目录约定

- `cmd/` —— 可执行入口，越薄越好。
- `pkg/` —— 对外可复用的库代码（`pkg/cmd`、`pkg/cmdutil`、`pkg/iostreams`）。
- `internal/` —— 私有代码，只能本项目导入（Go 编译器强制）。
- `api/` —— 后端 API 客户端封装（REST/GraphQL）。
- `pkg/cmd/<feature>/` —— 每个功能一个包，内含 `xxx.go`(命令) + `http.go`(API 调用) + `*_test.go`。

### 25.5 读源码的顺序建议

1. `cmd/gh/main.go` → `internal/ghcmd/cmd.go`（启动链）。
2. `pkg/cmdutil/factory.go`（依赖注入）。
3. `pkg/cmd/root/root.go`（命令树）。
4. 任选一个叶子，如 `pkg/cmd/version/version.go`（最简单）。
5. 中等复杂：`pkg/cmd/repo/list/`（三件套 + API + tableprinter + JSON 输出）。
6. 鉴权：`pkg/cmd/auth/` + `internal/config/`。

---

## 附录：格式化动词（fmt / Printf）

| 动词 | 含义 |
|---|---|
| `%v` | 默认格式；`%+v` 带字段名；`%#v` Go 语法 |
| `%d` `%s` `%t` | 整数 / 字符串 / 布尔 |
| `%f` `%e` | 浮点 / 科学计数 |
| `%x` `%X` | 十六进制 |
| `%q` | 带引号字符串 |
| `%p` | 指针地址 |
| `%T` | 类型名 |
| `%%` | 字面 % |
| `%w` | 仅 `fmt.Errorf`：包装错误 |
| `%[1]s` | 显式按参数序号取（gh 的 heredoc.Docf 用法） |

---

恭喜：这份手册全部消化 + 背写过关后，gh 源码对你不再有语法障碍，剩下的只是业务熟悉度。下一站：打开 `manual-comments-only.md` 开始默写。
