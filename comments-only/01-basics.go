// 主题 1：基础语法（包/变量常量类型/类型转换/函数/控制流）  节 1-5  —— 背写版
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 1. 包与模块
//   练习：跨包调用导出符号 strings.ToUpper 打印大写 "hi"。记得 import "strings"。
// ──────────────────────────────────────────────────────────────────────────────
func s01_packages() {
	header(1, "packages")
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 2. 变量、常量、类型
//   练习：包级 var 分组（推断/只给类型）、const+iota 枚举、新命名类型、函数内 := 多变量、零值判断。
// ──────────────────────────────────────────────────────────────────────────────

var (
	host    = "api.github.com"
	timeout = 30
	verbose bool
)

const (
	Read = iota
	Write
	Execute
)

type Celsius float64

func s02_vars() {
	header(2, "vars consts types")
	// TODO: a:=10; b,c:=20,"x"; x:=add(a,b); 打印 a b c x host timeout verbose Read Write Execute
	// TODO: var s string; var p *int; 打印 s=="" 和 p==nil
	fmt.Println("  [TODO] implement")
}

func add(a, b int) int { // 同类型参数合并写
	// TODO: return a + b
	return 0
}

// ──────────────────────────────────────────────────────────────────────────────
// 3. 基本类型与转换（无隐式转换）
//   练习：int->float64 显式转换；strconv.Itoa/Atoi；%d；无类型常量适配。记得 import "strconv"。
// ──────────────────────────────────────────────────────────────────────────────
func s03_types_convert() {
	header(3, "types & conversion")
	// TODO: var i int=42; f:=float64(i); s:=strconv.Itoa(i); num,err:=strconv.Atoi("07")
	// TODO: 打印 f s num err；Printf("n=%d\n", i)；const x=100; var f2 float64=x; 打印 f2
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 4. 函数（多返回值/命名返回/变参/闭包/函数值/defer 立即求值）
// ──────────────────────────────────────────────────────────────────────────────
func divmod(a, b int) (int, int) {
	// TODO: return a / b, a % b
	return 0, 0
}

func parseHost(s string) (host string, port int, err error) {
	// TODO: host=s; port=443; return
	return
}

func sum(nums ...int) int {
	// TODO: range nums 求和
	return 0
}

type BinOp func(int, int) int

func apply(op BinOp, a, b int) int {
	// TODO: return op(a, b)
	return 0
}

func s04_functions() {
	header(4, "functions")
	// TODO: q,r:=divmod(17,5); 打印 q r
	// TODO: sum(1,2,3) 和 sum([]int{4,5,6}...) 各打印一次
	// TODO: 闭包 add 捕获 base:=10，打印 add(5) 应 15
	// TODO: mul:=func(a,b int)int{return a*b}; apply(mul,3,4) 打印 12
	// TODO: defer 立即求值：i:=1; defer fmt.Println("  defer i =",i); i=99; fmt.Println("  now i =",i)
	// TODO: h,p,e:=parseHost("x"); 打印
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 5. 控制流（if/for/switch）
//   练习：if 带初始化语句；for 三种；range 三种取法；switch 多值合并+不贯穿；无表达式 switch。
// ──────────────────────────────────────────────────────────────────────────────
func s05_control_flow() {
	header(5, "control flow")
	// TODO: if x:=compute(); x>0 {...} else {...}
	// TODO: for C 风格 0..2；for n<3；range items
	// TODO: switch day:="Sat"; case "Sat","Sun"; default
	// TODO: 无表达式 switch
	fmt.Println("  [TODO] implement")
}

func compute() int {
	// TODO: return 5
	return 0
}
