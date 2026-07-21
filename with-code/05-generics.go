// 主题 5：泛型  节 15
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 15. 泛型（type parameters）
//   - Java 对照：泛型类似，但约束用接口表达，无通配符。
//   - 标准库 slices/maps 泛型包在 gh 里高频使用（如 slices.Contains/slices.MaxFunc）。
// ──────────────────────────────────────────────────────────────────────────────

// 泛型函数：类型参数 [T any]，T 是类型参数，any 是约束
func Map[T any, U any](in []T, fn func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// 自定义约束：~T 表示底层类型；comparable 是内置约束（可 ==）
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

type MyInt int // 命名类型，底层 int；因 ~int 也满足 Number

func s15_generics() {
	header(15, "generics")
	doubled := Map([]int{1, 2, 3}, func(x int) int { return x * 2 })
	fmt.Println("  Map:", doubled)
	fmt.Println("  Sum:", Sum([]MyInt{1, 2, 3}))
}
