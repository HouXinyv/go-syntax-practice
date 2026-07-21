// 主题 8：测试（table-driven）  节 22  —— 背写版
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 22. 测试（table-driven）
//   练习：定义 tc struct；cases 切片；range 调 add 比对 want，PASS/FAIL 打印。
//   add 定义在 01-basics.go（同包可见）。
// ──────────────────────────────────────────────────────────────────────────────
func s22_testing() {
	header(22, "testing")
	// TODO: type tc struct{name string; a,b,want int}; cases:=[]tc{{"positive",1,2,3},{"negative",-1,-2,-3},{"zero",0,0,0}}
	// TODO: range cases: got:=add(c.a,c.b); PASS/FAIL 打印
	fmt.Println("  [TODO] implement")
}
