// 主题 1：基础语法（包/变量常量类型/类型转换/函数/控制流）  节 1-5  —— 背写版（真·只有注释）
//
// 节函数 sNN_ 是空壳；下面的声明提示都由你凭记忆写出（变量/常量/类型/辅助函数）。
// 实现后 go run ./comments-only，对照 with-code/01-basics.go 各节输出。
package main

// ──────────────────────────────────────────────────────────────────────────────
// 1. 包与模块
//   练习：调用 strings.ToUpper("hi") 打印 "HI"。体会"跨包调用必须用大写首字母导出符号"。
//   提示：import "fmt" "strings"；函数体里 fmt.Println(strings.ToUpper("hi"))。
// ──────────────────────────────────────────────────────────────────────────────
func s01_packages() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 2. 变量、常量、类型
//   练习（在此文件写出声明）：
//     var ( host = "api.github.com"; timeout = 30; verbose bool )
//     const ( Read = iota; Write; Execute )
//     type Celsius float64
//     func add(a, b int) int { return a + b }
//   s02 函数体：a:=10; b,c:=20,"x"; x:=add(a,b); 打印 a b c x host timeout verbose Read Write Execute；
//              var s string; var p *int; 打印 s=="" 和 p==nil。
// ──────────────────────────────────────────────────────────────────────────────
func s02_vars() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 3. 基本类型与转换（无隐式转换）
//   练习：var i int=42; f:=float64(i); s:=strconv.Itoa(i); num,err:=strconv.Atoi("07");
//        Printf("n=%d\n", i); const x=100; var f2 float64=x; 打印。
//   提示：import "strconv"。
// ──────────────────────────────────────────────────────────────────────────────
func s03_types_convert() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 4. 函数（多返回值/命名返回/变参/闭包/函数值/defer 立即求值）
//   练习（在此文件写出辅助函数）：
//     func divmod(a, b int) (int, int) { return a/b, a%b }
//     func parseHost(s string) (host string, port int, err error) { host=s; port=443; return }
//     func sum(nums ...int) int { ... }            // 变参，内部是切片
//     type BinOp func(int, int) int
//     func apply(op BinOp, a, b int) int { return op(a, b) }
//   s04 函数体：调 divmod/sum(1,2,3)/sum([]int{4,5,6}...); 闭包 add 捕获 base:=10; apply(mul,3,4);
//             defer 立即求值演示（i:=1; defer 打印 i; i=99）。
// ──────────────────────────────────────────────────────────────────────────────
func s04_functions() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 5. 控制流（if/for/switch）
//   练习：if x:=compute(); x>0 {...}；for 三种；range 三种取法；
//        switch day:="Sat"; case "Sat","Sun"; default（不贯穿）；无表达式 switch。
//   提示：func compute() int { return 5 }
// ──────────────────────────────────────────────────────────────────────────────
func s05_control_flow() {
	// TODO: 实现本节。
}
