// Package main: Go 语法对照手册 · 讲解版（代码 + 注释）
//
// 这是"答案版"，按主题拆成多个文件：
//   00-main.go           调度 + build tag 注释
//   01-basics.go          基础语法（包/变量/类型/转换/函数/控制流）
//   02-collections.go     切片/map/字符串
//   03-typesystem.go      指针/结构体方法/接口/类型断言
//   04-errors.go          错误处理/defer
//   05-generics.go        泛型
//   06-concurrency.go     context/goroutine/sync
//   07-io-json-http.go    JSON/IO/HTTP+httpmock
//   08-testing.go         测试
//   09-cobra-gh.go        cobra + gh 三件套
//
// 运行：go run ./with-code
// 读者画像：熟悉 Python，懂一些 Java/C，零 Go 基础，目标是读懂 github.com/cli/cli（gh）。
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 0. 心智模型
//   Go = 编译型、静态类型、GC、原生并发、显式错误（无异常）、无继承（组合+接口）、无类（struct+方法）。
//   可见性靠首字母大小写（无 public/private 关键字）。
//   像 Java：静态类型/interface/GC/包。不像 Java：无 try/catch、无继承、首字母大小决定可见性。
//   像 Python：:= 、多返回值、切片。不像 Python：静态强类型、{} 不敏感、无列表推导。
// ──────────────────────────────────────────────────────────────────────────────

func main() {
	// 按节顺序调用；先 A1-A8 语法原子（最小语法点），再 1-25 主题节
	sections := []func(){
		a01_short_decl, a02_var_decl, a03_func_def, a04_func_call,
		a05_imports, a06_comments_braces, a07_strings, a08_nil_zero,
		s01_packages, s02_vars, s03_types_convert, s04_functions, s05_control_flow,
		s06_slices, s07_maps, s08_strings_rune,
		s09_pointers, s10_structs_methods, s11_interfaces, s12_type_assertion,
		s13_errors, s14_defer,
		s15_generics,
		s16_context, s17_goroutine_channel, s18_sync,
		s19_json_tags, s20_io, s21_http,
		s22_testing,
		s24_cobra, s25_gh_three_piece,
	}
	for _, fn := range sections {
		fn()
	}
	// s23 是文件级 build tag，无法在函数内演示，见本文件末注释块。
	fmt.Println("\n=== 全部节演示完成 ===")
}

// 标题打印小工具（数字编号节）
func header(n int, title string) {
	fmt.Printf("\n--- %02d %s ---\n", n, title)
}

// 标题打印小工具（文字标签节，用于 A1-A8 语法原子）
func section(tag, title string) {
	fmt.Printf("\n--- %s %s ---\n", tag, title)
}

// ──────────────────────────────────────────────────────────────────────────────
// 23. build tag / cgo / go:generate / lint（文件级，无法函数内演示，仅注释）
//   //go:build linux || darwin      —— 文件级条件编译
//   //go:generate go run gen.go     —— go generate 触发，生成代码
//   CGO_ENABLED=0 go build          —— 纯静态交叉编译
//   golangci-lint run ./... / go vet ./...  —— 静态检查
//
// 真实测试约定（不在本文件演示，但 gh 全用）：
//   文件名 xxx_test.go，函数 func TestXxx(t *testing.T)，包内即可 go test。
//
// 附录：fmt 动词速查
//   %v 默认 / %+v 带字段名 / %#v Go语法 / %d %s %t %f %x %q %p %T %% / %w 仅 Errorf 包装错误 / %[1]s 按序号取参数
// ──────────────────────────────────────────────────────────────────────────────
