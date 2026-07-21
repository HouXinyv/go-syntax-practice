// 主题 4：错误处理与 defer  节 13-14  —— 背写版
package main

import (
	"errors"
	"fmt"
)

// ──────────────────────────────────────────────────────────────────────────────
// 13. 错误处理（哨兵/自定义类型/%w 包装/Is/As/panic+recover）
// ──────────────────────────────────────────────────────────────────────────────
var ErrNotFound = errors.New("not found")

type MyError struct {
	Code int
	Msg  string
}

func (e *MyError) Error() string { /* TODO: return fmt.Sprintf("[%d] %s", e.Code, e.Msg) */ return "" }

func findUser(id int) (string, error) {
	// TODO: id<=0 时 return "", fmt.Errorf("findUser id=%d: %w", id, ErrNotFound)；否则 return "miao", nil
	return "", nil
}

func s13_errors() {
	header(13, "errors")
	// TODO: _,err:=findUser(0); 打印 err
	// TODO: errors.Is(err, ErrNotFound) 命中则打印
	// TODO: var me *MyError; errors.As(err, &me); 打印 me.Code
	// TODO: 匿名函数里 panic("boom") + defer recover 捕获打印
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 14. defer 专题（LIFO、立即求值、改命名返回值）
// ──────────────────────────────────────────────────────────────────────────────
func doubleCheck() (err error) {
	// TODO: defer 闭包：if err!=nil { err = fmt.Errorf("wrapped: %w", err) }
	// TODO: return errors.New("oops")
	return nil
}

type fakeFile struct{}

func (fakeFile) close() { /* TODO: fmt.Println("  fakeFile closed") */ }

func s14_defer() {
	header(14, "defer")
	// TODO: 两个 defer 打印（后进先出）；f:=fakeFile{}; defer f.close()
	// TODO: err:=doubleCheck(); 打印 err 应 "wrapped: oops"
	fmt.Println("  [TODO] implement")
}
