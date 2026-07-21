// 主题 5：泛型  节 15  —— 背写版
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 15. 泛型（type parameters、约束 ~T）
//   练习：泛型函数 Map/Sum；自定义约束 Number。gh 高频用 slices.Contains/MaxFunc。
// ──────────────────────────────────────────────────────────────────────────────
func Map[T any, U any](in []T, fn func(T) U) []U {
	// TODO: make([]U,len); range 填充；return out
	return nil
}

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs []T) T {
	// TODO: var s T; range 求和；return s
	var s T
	return s
}

type MyInt int

func s15_generics() {
	header(15, "generics")
	// TODO: doubled:=Map([]int{1,2,3}, func(x int)int{return x*2}); 打印
	// TODO: Sum([]MyInt{1,2,3}); 打印应 6
	fmt.Println("  [TODO] implement")
}
