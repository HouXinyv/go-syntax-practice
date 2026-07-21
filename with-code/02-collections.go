// 主题 2：集合（切片与数组 / map / 字符串字节rune）  节 6-8
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ──────────────────────────────────────────────────────────────────────────────
// 6. 切片与数组
//   - Java 对照：slice≈ArrayList；Python 对照：像 list 但元素类型固定。
//   - 核心：len/cap、底层数组共享、append 可能扩容换底层数组。
// ──────────────────────────────────────────────────────────────────────────────
func s06_slices() {
	header(6, "slices")
	var arr [3]int = [3]int{1, 2, 3} // 数组：长度是类型一部分
	s := []int{1, 2, 3}
	t := make([]int, 3)     // len=3
	u := make([]int, 3, 10) // len=3, cap=10
	fmt.Println(arr, s, t, u, len(u), cap(u))

	s = append(s, 4, 5)
	s = append(s, []int{6, 7}...)
	sub := s[1:4] // 左闭右开
	fmt.Println("  sub", sub)

	sub[0] = 99 // sub 共享 s 底层数组，改 sub 影响 s
	fmt.Println("  s after sub[0]=99:", s)

	dst := make([]int, len(sub))
	copy(dst, sub) // 独立拷贝
	fmt.Println("  copy", dst)

	var nilSlice []int // nil 切片
	empty := []int{}   // 非 nil 空切片
	fmt.Println("  nil==nil?", nilSlice == nil, "empty==nil?", empty == nil)
}

// ──────────────────────────────────────────────────────────────────────────────
// 7. map
//   - Java 对照：≈HashMap；Python 对照：≈dict。
//   - nil map 只读不能写（写会 panic）；读不存在的 key 返回零值不报错。
// ──────────────────────────────────────────────────────────────────────────────
func s07_maps() {
	header(7, "maps")
	m := map[string]int{"a": 1, "b": 2}
	m2 := make(map[string]int) // 可写空 map
	m2["x"] = 9
	fmt.Println(m, m2)

	v, ok := m["a"] // comma-ok：判断 key 是否存在
	fmt.Println("  v, ok:", v, ok)
	if _, ok := m["missing"]; !ok {
		fmt.Println("  missing: 不存在")
	}
	delete(m, "a")
	for k, v := range m { // 顺序随机
		fmt.Println("  range map", k, v)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// 8. 字符串、字节、rune
//   - Go 字符串是不可变字节序列（不是 rune 序列）。[]byte 转换会拷贝。
//   - range 字符串按 UTF-8 解码出 rune。
// ──────────────────────────────────────────────────────────────────────────────
func s08_strings_rune() {
	header(8, "strings bytes rune")
	s := "Hello, 世界"
	fmt.Println("  len(bytes)=", len(s), "rune count=", utf8.RuneCountInString(s))
	for i, r := range s { // i=字节下标, r=rune(int32)
		fmt.Printf("  %d:%c", i, r)
	}
	fmt.Println()

	b := []byte(s) // 转换会拷贝
	b[0] = 'h'
	fmt.Println("  ", string(b))

	fmt.Println("  ToUpper:", strings.ToUpper(s))
	fmt.Println("  Split:", strings.Split("a,b,c", ","))
	fmt.Println("  Join:", strings.Join([]string{"a", "b"}, "-"))

	raw := `line1
line2\n` // 反引号原始字符串：\n 不转义
	fmt.Println("  raw contains literal \\n:", strings.Contains(raw, `\n`))
}
