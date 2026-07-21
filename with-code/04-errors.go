// 主题 4：错误处理与 defer  节 13-14
package main

import (
	"errors"
	"fmt"
)

// ──────────────────────────────────────────────────────────────────────────────
// 13. 错误处理（无异常，错误是值）
//   - error 是内置接口：Error() string。
//   - 哨兵错误用 errors.Is 比较；自定义错误类型用 errors.As 提取。
//   - fmt.Errorf 的 %w 包装原错误保留链。
//   - panic/recover 用于真正不可恢复的错误（极少用）。
// ──────────────────────────────────────────────────────────────────────────────
var ErrNotFound = errors.New("not found")

type MyError struct {
	Code int
	Msg  string
}

func (e *MyError) Error() string { return fmt.Sprintf("[%d] %s", e.Code, e.Msg) }

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("findUser id=%d: %w", id, ErrNotFound)
	}
	return "miao", nil
}

func s13_errors() {
	header(13, "errors")
	_, err := findUser(0)
	fmt.Println("  err:", err)
	if errors.Is(err, ErrNotFound) { // 链中是否有哨兵
		fmt.Println("  命中 ErrNotFound")
	}
	var me *MyError
	if errors.As(err, &me) { // 提取链中某类型
		fmt.Println("  code:", me.Code)
	}

	// panic + recover
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("  recovered:", r)
			}
		}()
		panic("boom")
	}()
}

// ──────────────────────────────────────────────────────────────────────────────
// 14. defer 专题（LIFO、立即求值、改命名返回值）
// ──────────────────────────────────────────────────────────────────────────────
func doubleCheck() (err error) {
	defer func() { // defer 闭包能改命名返回值
		if err != nil {
			err = fmt.Errorf("wrapped: %w", err)
		}
	}()
	return errors.New("oops")
}

type fakeFile struct{}

func (fakeFile) close() { fmt.Println("  fakeFile closed") }

func s14_defer() {
	header(14, "defer")
	defer fmt.Println("  defer 1 (last)")
	defer fmt.Println("  defer 2 (first)")

	f := fakeFile{}
	defer f.close()

	err := doubleCheck()
	fmt.Println("  doubleCheck:", err)
}
