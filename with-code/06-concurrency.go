// 主题 6：并发（context / goroutine 与 channel / sync）  节 16-18
package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ──────────────────────────────────────────────────────────────────────────────
// 16. context（取消/超时/值传递）
//   - Java 对照：≈ Future.cancel + ThreadLocal，但传染式贯穿调用链。
//   - 惯例：长操作首参 ctx context.Context。
// ──────────────────────────────────────────────────────────────────────────────
func doWork(ctx context.Context, name string) error {
	select {
	case <-time.After(50 * time.Millisecond):
		fmt.Println("  ", name, "done")
		return nil
	case <-ctx.Done(): // ctx 被取消/超时
		return ctx.Err()
	}
}

func s16_context() {
	header(16, "context")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := doWork(ctx, "job")
	fmt.Println("  err:", err) // context deadline exceeded

	ctx2, cancel2 := context.WithCancel(context.Background())
	go doWork(ctx2, "bg")
	cancel2() // 手动取消
	time.Sleep(60 * time.Millisecond)

	ctx3 := context.WithValue(context.Background(), "reqID", "abc-123")
	fmt.Println("  reqID:", ctx3.Value("reqID"))
}

// ──────────────────────────────────────────────────────────────────────────────
// 17. goroutine 与 channel
//   - goroutine ≈ 轻量线程；channel ≈ BlockingQueue（CSP 模型）。
//   - 口诀：不要通过共享内存通信，而通过通信共享内存。
//   - 无缓冲 channel：发送和接收必须同时就绪（同步握手）。
//   - 向已关闭 channel 发送会 panic；range channel 在 close 后退出。
// ──────────────────────────────────────────────────────────────────────────────
func s17_goroutine_channel() {
	header(17, "goroutine & channel")
	ch := make(chan int)
	go func() { ch <- 42 }() // 无缓冲：发送阻塞到有人接收
	fmt.Println("  recv:", <-ch)

	buf := make(chan int, 2) // 缓冲
	buf <- 1
	buf <- 2
	fmt.Println("  buf:", <-buf, <-buf)

	// close + range
	gen := func() chan int {
		c := make(chan int)
		go func() {
			defer close(c)
			for i := 0; i < 3; i++ {
				c <- i
			}
		}()
		return c
	}
	fmt.Print("  range:")
	for x := range gen() {
		fmt.Print(" ", x)
	}
	fmt.Println()

	// select 多路复用
	select {
	case <-time.After(10 * time.Millisecond):
		fmt.Println("  select: timeout branch")
	case v := <-make(chan int):
		fmt.Println("  select:", v)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// 18. sync（Mutex / WaitGroup / Once / atomic）
//   - ⚠️ 循环里起 goroutine 要把 i 当参数传入，否则闭包捕获会错乱。
// ──────────────────────────────────────────────────────────────────────────────
func s18_sync() {
	header(18, "sync")
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Println("  worker", i)
		}(i)
	}
	wg.Wait()

	var mu sync.Mutex
	m := map[int]int{}
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mu.Lock()
			m[i] = i * 2
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println("  map:", m)

	var once sync.Once
	load := func() { once.Do(func() { fmt.Println("  init once") }) }
	load()
	load()

	var n int64
	atomic.AddInt64(&n, 1)
	fmt.Println("  atomic:", atomic.LoadInt64(&n))
}
