// 主题 6：并发（context/goroutine 与 channel/sync）  节 16-18  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 16. context（取消/超时/值传递）
//   练习（在此文件写声明）：
//     func doWork(ctx context.Context, name string) error {
//       select {
//       case <-time.After(50*time.Millisecond): fmt.Println("  ", name, "done"); return nil
//       case <-ctx.Done(): return ctx.Err()
//       }
//     }
//   s16 函数体：ctx,cancel:=context.WithTimeout(context.Background(),10*time.Millisecond); defer cancel();
//     err:=doWork(ctx,"job"); 打印 err（context deadline exceeded）;
//     ctx2,cancel2:=context.WithCancel(...); go doWork(ctx2,"bg"); cancel2(); sleep;
//     ctx3:=context.WithValue(...,"reqID","abc-123"); 打印 ctx3.Value("reqID")。
//   提示：import "fmt" "context" "time"。
// ──────────────────────────────────────────────────────────────────────────────
func s16_context() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 17. goroutine 与 channel
//   练习：无缓冲 ch:=make(chan int); go func(){ch<-42}(); <-ch;
//        缓冲 buf:=make(chan int,2); 发 1,2; 收;
//        gen 闭包 go func(){defer close(c); for i:=0;i<3;i++{c<-i}}(); range;
//        select: case <-time.After(10ms) / case v:=<-make(chan int)。
//   提示：import "fmt" "time"。
// ──────────────────────────────────────────────────────────────────────────────
func s17_goroutine_channel() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 18. sync（WaitGroup/Mutex/Once/atomic）
//   ⚠️ 循环起 goroutine 要把 i 当参数传入。
//   练习：sync.WaitGroup 起 3 worker 打印 i; sync.Mutex 保护并发写 map;
//        sync.Once 只初始化一次; atomic.AddInt64/LoadInt64。
//   提示：import "fmt" "sync" "sync/atomic"。
// ──────────────────────────────────────────────────────────────────────────────
func s18_sync() {
	// TODO: 实现本节。
}
