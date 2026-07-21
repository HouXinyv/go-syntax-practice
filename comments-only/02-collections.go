// 主题 2：集合（切片与数组/map/字符串字节rune）  节 6-8  —— 背写版
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 6. 切片与数组
//   练习：数组 [3]int；切片字面量；make(len)/make(len,cap)；append+展开；[low:high]；共享底层；copy；nil vs 空。
// ──────────────────────────────────────────────────────────────────────────────
func s06_slices() {
	header(6, "slices")
	// TODO: var arr [3]int=...; s:=[]int{1,2,3}; t:=make([]int,3); u:=make([]int,3,10)
	// TODO: 打印 arr s t u len(u) cap(u)
	// TODO: append 4,5 和 []int{6,7}...；sub:=s[1:4]；sub[0]=99 改 s；copy；nil/empty 比较
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 7. map
//   练习：字面量初始化；make 空 map；comma-ok 读；delete；range（顺序随机）。
// ──────────────────────────────────────────────────────────────────────────────
func s07_maps() {
	header(7, "maps")
	// TODO: m:=map[string]int{"a":1,"b":2}; m2:=make(...); m2["x"]=9; 打印
	// TODO: v,ok:=m["a"]；判 missing；delete；range
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 8. 字符串、字节、rune
//   练习：len(字节) vs utf8.RuneCountInString；range 字符串得 (字节下标,rune)；[]byte 转换；strings 包；原始字符串。
//   记得 import "strings" 和 "unicode/utf8"。
// ──────────────────────────────────────────────────────────────────────────────
func s08_strings_rune() {
	header(8, "strings bytes rune")
	// TODO: s:="Hello, 世界"; len 与 utf8.RuneCountInString
	// TODO: range 打印 i:r；[]byte 转换改首字母；strings.ToUpper/Split/Join
	// TODO: 原始字符串反引号，验证 \n 不转义（strings.Contains(raw, `\n`)）
	fmt.Println("  [TODO] implement")
}
