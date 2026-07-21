// 主题 6：并发（context/goroutine 与 channel/sync）  节 16-18  —— 背写版
package main

import (
	"context"
	"fmt"
)

// ──────────────────────────────────────────────────────────────────────────────
// 16. context（取消/超时/值传递）
//   练习：WithTimeout+defer cancel；doWork 用 select 监听 ctx.Done()；WithValue。
//   记得 import "time"。
// ──────────────────────────────────────────────────────────────────────────────
func doWork(ctx context.Context, name string) error {
	// TODO: select { case <-time.After(50ms): 打印 done; case <-ctx.Done(): return ctx.Err() }
	return nil
}

func s16_context() {
	header(16, "context")
	// TODO: ctx,cancel:=context.WithTimeout(context.Background(),10*time.Millisecond); defer cancel()
	// TODO: err:=doWork(ctx,"job"); 打印 err（context deadline exceeded）
	// TODO: ctx2,cancel2:=context.WithCancel(...); go doWork(ctx2,"bg"); cancel2(); sleep
	// TODO: ctx3:=context.WithValue(...,"reqID","abc-123"); 打印 ctx3.Value("reqID")
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 17. goroutine 与 channel
//   练习：无缓冲 channel；缓冲 channel；close+range；select 超时。
//   记得 import "time"。
// ──────────────────────────────────────────────────────────────────────────────
func s17_goroutine_channel() {
	header(17, "goroutine & channel")
	// TODO: 无缓冲 ch:=make(chan int); go func(){ch<-42}(); <-ch
	// TODO: 缓冲 buf:=make(chan int,2); 发 1,2; 收
	// TODO: gen 闭包：go func(){defer close(c); for i:=0;i<3;i++{c<-i}}(); range
	// TODO: select: case <-time.After(10ms) / case v:=<-make(chan int)
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 18. sync（WaitGroup/Mutex/Once/atomic）
//   ⚠️ 循环起 goroutine 要把 i 当参数传入。
//   记得 import "sync" 和 "sync/atomic"。
// ──────────────────────────────────────────────────────────────────────────────
func s18_sync() {
	header(18, "sync")
	// TODO: WaitGroup 起 3 个 worker 打印 i
	// TODO: Mutex 保护并发写 map
	// TODO: sync.Once 只初始化一次
	// TODO: atomic.AddInt64/LoadInt64
	fmt.Println("  [TODO] implement")
}
