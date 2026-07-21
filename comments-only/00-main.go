// Package main: Go 语法对照手册 · 背写版（只有注释 + 空函数壳）
//
// 本目录所有文件都是"真·只有注释"：
//   - 节函数 aNN_/sNN_ 留空壳（函数体只有注释），你凭记忆填函数体。
//   - 所有 类型/常量/变量/辅助函数 都以注释提示形式给出，由你凭记忆写出声明。
//   - 唯一给定的基础设施：main()（调度）、header()、section()（标题打印）——这些不是练习点，无需自己写。
//
// 用法：实现某节后 go run ./comments-only，对照 with-code 同名文件该节输出是否一致。
//      需要新包时自行加 import（Go 不允许未使用 import，编译报错也是练习）。
//      节 7/18 输出顺序可能不同，属正常，看内容不看顺序。
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 0. 心智模型：编译型/静态类型/GC/原生并发/显式错误/无继承/可见性靠首字母大小写。
// ──────────────────────────────────────────────────────────────────────────────

func main() {
	// 先 A1-A8 语法原子（最小语法点），再 1-25 主题节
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
	fmt.Println("\n=== 全部节演示完成 ===")
}

// 基础设施（给定，无需自己写）：数字编号节标题
func header(n int, title string) {
	fmt.Printf("\n--- %02d %s ---\n", n, title)
}

// 基础设施（给定，无需自己写）：文字标签节标题（A1-A8 用）
func section(tag, title string) {
	fmt.Printf("\n--- %s %s ---\n", tag, title)
}

// ──────────────────────────────────────────────────────────────────────────────
// 23. build tag / cgo / go:generate / lint（文件级，仅注释）
//   //go:build linux || darwin   /  //go:generate go run gen.go  /  CGO_ENABLED=0 go build  /  golangci-lint run ./... / go vet ./...
//   真实测试约定：文件 xxx_test.go，函数 func TestXxx(t *testing.T)，go test。
//   fmt 动词： %v %+v %#v %d %s %t %f %x %q %p %T %% %w %[1]s
// ──────────────────────────────────────────────────────────────────────────────
