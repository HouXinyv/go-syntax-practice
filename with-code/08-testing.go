// 主题 8：测试（table-driven）  节 22
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 22. 测试（table-driven）
//   - 真实测试在 _test.go 里用 func TestXxx(t *testing.T)；这里把表驱动逻辑写成普通函数演示。
//   - gh 用 testify 的 assert/require；assert 失败继续，require 失败立即停。
// ──────────────────────────────────────────────────────────────────────────────
func s22_testing() {
	header(22, "testing")
	type tc struct {
		name string
		a, b int
		want int
	}
	cases := []tc{
		{"positive", 1, 2, 3},
		{"negative", -1, -2, -3},
		{"zero", 0, 0, 0},
	}
	for _, c := range cases {
		got := add(c.a, c.b) // add 定义在 01-basics.go，同包可见
		if got != c.want {
			fmt.Printf("  FAIL %s: got %d want %d\n", c.name, got, c.want)
		} else {
			fmt.Printf("  PASS %s\n", c.name)
		}
	}
}
