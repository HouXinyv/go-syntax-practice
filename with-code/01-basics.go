// 主题 1：基础语法（包与模块 / 变量常量类型 / 类型转换 / 函数 / 控制流）  节 1-5
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ──────────────────────────────────────────────────────────────────────────────
// 1. 包与模块
//   - module（go.mod）= 依赖根；package = 同目录文件分组；package main + func main 才是可执行入口。
//   - Java 对照：module≈Maven artifact，package≈Java package（但 Go 一目录只能一 package）。
//   - 可见性：首字母大写=导出，小写=包内私有；internal/ 下的包只能被父目录树导入。
// ──────────────────────────────────────────────────────────────────────────────
func s01_packages() {
	header(1, "packages")
	// 跨包调用必须用大写首字母的导出符号
	fmt.Println(strings.ToUpper("hi")) // strings.ToUpper 导出；strings 里的小写函数包外不可见
	// import 的别名/点导入/下划线导入见 gh 里常见别名如 mypkg "path"
}

// ──────────────────────────────────────────────────────────────────────────────
// 2. 变量、常量、类型
//   - var/const/type 可在包级声明；:= 只能在函数内。
//   - Python 对照：:= 像 x=1 的推断感，但左值至少一个新变量。
//   - 零值：数值0/bool false/string""/指针接口slice map chan func nil。
// ──────────────────────────────────────────────────────────────────────────────

var (
	host    = "api.github.com" // 推断 string
	timeout = 30               // 推断 int
	verbose bool              // 只给类型，零值 false
)

const (
	Read = iota // 0
	Write       // 1，重复上一行表达式
	Execute     // 2
)

type Celsius float64 // 新命名类型，与 float64 不同类型，需显式转换

func s02_vars() {
	header(2, "vars consts types")
	a := 10                 // 短声明，推断 int
	b, c := 20, "x"         // 多变量同时声明
	x := add(a, b)          // 接收函数返回值
	fmt.Println(a, b, c, x, host, timeout, verbose, Read, Write, Execute)

	var s string // 零值 ""
	var p *int   // 零值 nil
	fmt.Println(s == "", p == nil)
	_ = Celsius(36.5)
}

// 同类型参数合并写
func add(a, b int) int { return a + b }

// ──────────────────────────────────────────────────────────────────────────────
// 3. 基本类型与转换（无隐式转换）
//   - Go 不会隐式 int->int64/float64，必须显式 T(v)。
// ──────────────────────────────────────────────────────────────────────────────
func s03_types_convert() {
	header(3, "types & conversion")
	var i int = 42
	// var f float64 = i   // 编译错误：不能隐式转换
	f := float64(i)               // 显式转换
	s := strconv.Itoa(i)          // int -> string "42"
	num, err := strconv.Atoi("07") // string -> int，返回 (值, 错误)
	fmt.Println(f, s, num, err)
	fmt.Printf("n=%d\n", i)
	const x = 100          // 无类型常量
	var f2 float64 = x     // 常量按需适配
	fmt.Println(f2)
}

// ──────────────────────────────────────────────────────────────────────────────
// 4. 函数（多返回值、命名返回、变参、闭包、函数值、defer 立即求值）
//   - Java 对照：函数是一等值（赋值/传参/返回）。多返回值惯例：(result, error)。
// ──────────────────────────────────────────────────────────────────────────────

// 多返回值
func divmod(a, b int) (int, int) { return a / b, a % b }

// 命名返回值：返回变量已声明，return 可裸写
func parseHost(s string) (host string, port int, err error) {
	host = s
	port = 443
	return
}

// 变参函数：参数个数可变，内部是切片
func sum(nums ...int) int {
	total := 0
	for _, n := range nums { // range 返回 (index, value)，_ 丢弃 index
		total += n
	}
	return total
}

// 函数类型
type BinOp func(int, int) int

func apply(op BinOp, a, b int) int { return op(a, b) }

func s04_functions() {
	header(4, "functions")
	q, r := divmod(17, 5)
	fmt.Println(q, r)
	fmt.Println(sum(1, 2, 3), sum([]int{4, 5, 6}...)) // 逐个传 / slice... 展开

	base := 10
	add := func(x int) int { return x + base } // 闭包捕获 base
	fmt.Println(add(5))                         // 15
	mul := func(a, b int) int { return a * b }
	fmt.Println(apply(mul, 3, 4))

	// defer：LIFO，参数立即求值、延迟执行
	i := 1
	defer fmt.Println("  defer i =", i) // 打印 1（参数此刻求值）
	i = 99
	fmt.Println("  now i =", i) // 99

	h, p, e := parseHost("x")
	fmt.Println("  parsed", h, p, e)
}

// ──────────────────────────────────────────────────────────────────────────────
// 5. 控制流（if / for / switch）
//   - Go 只有 for（无 while/do-while）；switch 默认不贯穿。
//   - if/for/switch 都支持"初始化语句"。
// ──────────────────────────────────────────────────────────────────────────────
func s05_control_flow() {
	header(5, "control flow")
	if x := compute(); x > 0 { // x 只在 if/else 块内可见
		fmt.Println("  正", x)
	} else {
		fmt.Println("  非正", x)
	}

	for i := 0; i < 3; i++ { // C 风格
		fmt.Println("  for", i)
	}
	n := 0
	for n < 3 { // while 语义
		n++
	}

	items := []string{"a", "b", "c"}
	for idx, v := range items {
		fmt.Println("  range", idx, v)
	}

	switch day := "Sat"; day {
	case "Sat", "Sun": // 多值合并
		fmt.Println("  周末")
	default:
		fmt.Println("  工作日")
	}

	switch { // 无表达式 switch = 多分支 if
	case 1 > 2:
		fmt.Println("  不会到这")
	default:
		fmt.Println("  else 分支")
	}
}

func compute() int { return 5 }
