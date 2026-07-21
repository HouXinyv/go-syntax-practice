// 主题 0：语法原子（读后续所有节前必须会的最小语法点）  节 A1-A8
//
// 这一节不讲概念，只讲"字母和符号"层面的事：:=、var、func、import、点调用、注释、字符串、nil。
// 看懂这一节，再读 01-basics.go 就不会被符号卡住。
package main

import (
	"fmt"
	"strings"
)

// ──────────────────────────────────────────────────────────────────────────────
// A1. := 短变量声明（最常用，务必吃透）
//   := 干一件事：声明一个新变量 + 赋值 + 类型由右边自动推断。类似 Python 的 a = 10，但静态类型。
//   规则：① 只能在函数内用；② 左边至少有一个新变量；③ 一次可声明多个，类型可不同。
// ──────────────────────────────────────────────────────────────────────────────
func a01_short_decl() {
	section("A1", "短变量声明 :=")
	a := 10          // 声明 a，推断 int，赋 10
	s := "hi"        // 声明 s，推断 string
	b, c := 20, "x"  // 一次声明多个，b 是 int、c 是 string
	fmt.Println("  ", a, s, b, c)

	// a := 30        // ❌ 错：a 不是新变量，不能再用 :=
	a = 30           // ✓ a 已存在，用 = 重新赋值
	fmt.Println("  reassign a =", a)

	// 特例：多赋值时只要左边有一个新变量就合法
	a, d := 40, 99   // ✓ a 是旧的、d 是新的，整个 := 合法；a 被改写，d 新建
	fmt.Println("  a, d =", a, d)
}

// ──────────────────────────────────────────────────────────────────────────────
// A2. var 声明（:= 的"显式"版本）
//   何时用 var 不用 :=：① 函数外（包级）只能用 var；② 只声明不赋值（给零值）；③ 想明确写类型。
// ──────────────────────────────────────────────────────────────────────────────
var pkgLevel = "我在函数外，只能用 var" // 包级声明

func a02_var_decl() {
	section("A2", "var 声明")
	var x int      // 只给类型，不赋值 → x = 0（int 的零值）
	var y = 10     // 用 var 但省类型，类型推断
	var z int = 20 // 用 var 且写死类型
	fmt.Println("  ", x, y, z, pkgLevel)

	// var 也能分组写
	var (
		p = 1
		q = 2
	)
	fmt.Println("  grouped:", p, q)
}

// ──────────────────────────────────────────────────────────────────────────────
// A3. func 函数定义
//   形式：func 名字(参数列表) 返回值 { 函数体 }
//   参数列表：同类型可合并写 (a, b int)；返回值可多个 (int, error)；可命名。
// ──────────────────────────────────────────────────────────────────────────────
func greet(name string) string { // 一个参数、一个返回值
	return "hello " + name
}

func divmod2(a, b int) (int, int) { // 同类型参数合并；两个返回值
	return a / b, a % b
}

func namedReturn() (msg string, ok bool) { // 命名返回值：return 可裸写
	msg = "done"
	ok = true
	return
}

func a03_func_def() {
	section("A3", "func 定义")
	fmt.Println("  ", greet("miao"))
	q, r := divmod2(17, 5)
	fmt.Println("  divmod:", q, r)
	m, ok := namedReturn()
	fmt.Println("  named:", m, ok)
}

// ──────────────────────────────────────────────────────────────────────────────
// A4. 函数调用与"点调用"
//   调用：名字(参数)。点 . 表示"属于"：fmt.Println = fmt 包里的 Println。
//   嵌套：内层先执行，结果传给外层，和 Python print("hi".upper()) 一样。
// ──────────────────────────────────────────────────────────────────────────────
func a04_func_call() {
	section("A4", "函数调用与点调用")
	fmt.Println("  hi")                       // 调 fmt 包的 Println
	upper := strings.ToUpper("hi")           // 调 strings 包的 ToUpper，结果存 upper
	fmt.Println("  ", upper)
	fmt.Println("  ", strings.ToUpper("hi"))  // 嵌套：先 ToUpper 得 "HI"，再 Println 打印
}

// ──────────────────────────────────────────────────────────────────────────────
// A5. import 导入包
//   用别的包前必须 import。包名首字母大写 = 导出（能用），小写 = 私有（包外不可见）。
//   写法：单行 "fmt"；分组 ( "fmt" "strings" )；别名 m "path"；点 . "pkg"（省前缀，少用）；下划线 _ "pkg"（只跑 init）。
// ──────────────────────────────────────────────────────────────────────────────
func a05_imports() {
	section("A5", "import 导入包")
	// 本文件顶部 import 了 fmt 和 strings，所以这里能用：
	fmt.Println("  用 fmt 打印；用 strings 反转:", reverseString("abc"))
	// 铁律：import 了就必须用，不用就编译报错。
}

func reverseString(s string) string {
	// 一个小练习：把字符串反转（演示 strings 包的用法不直接，这里手动拼）
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ──────────────────────────────────────────────────────────────────────────────
// A6. 注释与大括号
//   // 行注释（到行尾）；/* 块注释 */（少用）。Go 用 {} 划分代码块，缩进不敏感（不像 Python）。
// ──────────────────────────────────────────────────────────────────────────────
func a06_comments_braces() {
	section("A6", "注释与大括号")
	// 这是一行注释，编译器忽略
	/* 这是块注释，也忽略，Go 里少用 */
	if true { // if 块用 {} 包裹
		fmt.Println("  in if block")
	}
	// 缩进可以用空格或 tab，不影响语义（gofmt 会统一成 tab）
}

// ──────────────────────────────────────────────────────────────────────────────
// A7. 字符串字面量
//   双引号 "..."：支持转义（\n 换行、\t 制表）。
//   反引号 `...`：原始字符串，不转义，可跨行（gh 的 heredoc 就基于这种多行）。
// ──────────────────────────────────────────────────────────────────────────────
func a07_strings() {
	section("A7", "字符串字面量")
	fmt.Println("  双引号: a\nb\tc") // \n 换行 \t 制表
	raw := `反引号里 \n 是字面两字符
还能跨行`
	fmt.Println("  反引号:")
	fmt.Println("  " + raw)
}

// ──────────────────────────────────────────────────────────────────────────────
// A8. nil 与零值
//   Go 没有"未赋值"，声明了就有零值：数值 0、bool false、string ""、
//   指针/接口/slice/map/chan/func 都是 nil。
// ──────────────────────────────────────────────────────────────────────────────
func a08_nil_zero() {
	section("A8", "nil 与零值")
	var i int      // 0
	var b bool     // false
	var s string   // ""
	var p *int     // nil
	var sl []int   // nil
	var m map[string]int // nil
	fmt.Printf("  int=%d bool=%t string=%q ptr=%v slice=%v map=%v\n", i, b, s, p, sl, m)
	fmt.Println("  slice == nil?", sl == nil, " map == nil?", m == nil)
}
