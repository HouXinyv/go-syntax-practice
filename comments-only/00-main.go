// Package main: Go 语法对照手册 · 背写版（只有注释 + 可编译空壳）
//
// 按主题拆成多个文件，与 with-code/ 一一对应。本目录保留 类型/接口/常量声明 与 函数签名（脚手架），
// 但函数体全部掏空为 // TODO 提示 + [TODO] implement 占位。
//
// 用法：逐个实现函数体，删掉 [TODO] implement 占位行，go run ./comments-only 看该节输出是否与 with-code 一致。
//      需要新包时自行加 import（Go 不允许未使用 import，编译报错也是练习）。
//      节 7/18 输出顺序可能不同，属正常，看内容不看顺序。
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 0. 心智模型：编译型/静态类型/GC/原生并发/显式错误/无继承/可见性靠首字母大小写。
// ──────────────────────────────────────────────────────────────────────────────

func main() {
	sections := []func(){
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

// 标题打印小工具（已实现，无需改）
func header(n int, title string) {
	fmt.Printf("\n--- %02d %s ---\n", n, title)
}

// ──────────────────────────────────────────────────────────────────────────────
// 23. build tag / cgo / go:generate / lint（文件级，仅注释）
//   //go:build linux || darwin   /  //go:generate go run gen.go  /  CGO_ENABLED=0 go build  /  golangci-lint run ./... / go vet ./...
//   真实测试约定：文件 xxx_test.go，函数 func TestXxx(t *testing.T)，go test。
//   fmt 动词： %v %+v %#v %d %s %t %f %x %q %p %T %% %w %[1]s
// ──────────────────────────────────────────────────────────────────────────────
