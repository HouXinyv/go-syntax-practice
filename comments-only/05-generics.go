// 主题 5：泛型  节 15  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 15. 泛型（type parameters、约束 ~T）
//   练习（在此文件写声明）：
//     func Map[T any, U any](in []T, fn func(T) U) []U {
//       out := make([]U, len(in)); for i,v := range in { out[i]=fn(v) }; return out
//     }
//     type Number interface { ~int | ~int64 | ~float64 }   // ~T 表示底层类型
//     func Sum[T Number](xs []T) T { var s T; for _, x := range xs { s += x }; return s }
//     type MyInt int   // 命名类型，底层 int，因 ~int 满足 Number
//   s15 函数体：doubled:=Map([]int{1,2,3}, func(x int)int{return x*2}); 打印;
//     Sum([]MyInt{1,2,3}) 打印应 6。
//   提示：import "fmt"。
// ──────────────────────────────────────────────────────────────────────────────
func s15_generics() {
	// TODO: 实现本节。
}
