// 主题 4：错误处理与 defer  节 13-14  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 13. 错误处理（哨兵/自定义类型/%w 包装/Is/As/panic+recover）
//   练习（在此文件写声明）：
//     var ErrNotFound = errors.New("not found")          // 哨兵错误
//     type MyError struct { Code int; Msg string }
//     func (e *MyError) Error() string { return fmt.Sprintf("[%d] %s", e.Code, e.Msg) }
//     func findUser(id int) (string, error) {
//       if id <= 0 { return "", fmt.Errorf("findUser id=%d: %w", id, ErrNotFound) }
//       return "miao", nil
//     }
//   s13 函数体：_,err:=findUser(0); 打印 err;
//     errors.Is(err, ErrNotFound) 命中打印;
//     var me *MyError; errors.As(err, &me); 打印 me.Code;
//     匿名函数里 panic("boom") + defer recover 捕获打印。
//   提示：import "fmt" "errors"。
// ──────────────────────────────────────────────────────────────────────────────
func s13_errors() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 14. defer 专题（LIFO、立即求值、改命名返回值）
//   练习（在此文件写声明）：
//     func doubleCheck() (err error) {
//       defer func() { if err != nil { err = fmt.Errorf("wrapped: %w", err) } }()
//       return errors.New("oops")
//     }
//     type fakeFile struct{}
//     func (fakeFile) close() { fmt.Println("  fakeFile closed") }
//   s14 函数体：两个 defer 打印（后进先出）; f:=fakeFile{}; defer f.close();
//     err:=doubleCheck(); 打印 err 应 "wrapped: oops"。
// ──────────────────────────────────────────────────────────────────────────────
func s14_defer() {
	// TODO: 实现本节。
}
