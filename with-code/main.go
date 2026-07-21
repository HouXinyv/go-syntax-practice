// Package main: Go 语法对照手册 · 讲解版（代码 + 注释）
//
// 这是"答案版"：每个语法点是一个可运行函数，含 Java/Python 对照说明。
// 运行：go run ./with-code
// 对照：实现 comments-only/main.go 后，go run ./comments-only 应输出与本文件一致的内容。
//
// 读者画像：熟悉 Python，懂一些 Java/C，零 Go 基础，目标是读懂 github.com/cli/cli（gh）。
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
)

// ──────────────────────────────────────────────────────────────────────────────
// 0. 心智模型
//   Go = 编译型、静态类型、GC、原生并发、显式错误（无异常）、无继承（组合+接口）、无类（struct+方法）。
//   可见性靠首字母大小写（无 public/private 关键字）。
// ──────────────────────────────────────────────────────────────────────────────

func main() {
	// 按节顺序调用；每节先打印标题，再打印演示输出
	sections := []func(){
		s01_packages,
		s02_vars,
		s03_types_convert,
		s04_functions,
		s05_control_flow,
		s06_slices,
		s07_maps,
		s08_strings_rune,
		s09_pointers,
		s10_structs_methods,
		s11_interfaces,
		s12_type_assertion,
		s13_errors,
		s14_defer,
		s15_generics,
		s16_context,
		s17_goroutine_channel,
		s18_sync,
		s19_json_tags,
		s20_io,
		s21_http,
		s22_testing,
		s24_cobra,
		s25_gh_three_piece,
	}
	for _, fn := range sections {
		fn()
	}
	// s23 是文件级 build tag，无法在函数内演示，见文件末注释块。
	fmt.Println("\n=== 全部节演示完成 ===")
}

// 标题打印小工具
func header(n int, title string) {
	fmt.Printf("\n--- %02d %s ---\n", n, title)
}

// ──────────────────────────────────────────────────────────────────────────────
// 1. 包与模块
//   - module（go.mod）= 依赖根；package = 同目录文件分组；package main + func main 才是可执行入口。
//   - Java 对照：module≈Maven artifact，package≈Java package（但 Go 一目录只能一 package）。
//   - 可见性：首字母大写=导出，小写=包内私有；internal/ 下的包只能被父目录树导入。
// ──────────────────────────────────────────────────────────────────────────────
func s01_packages() {
	header(1, "packages")
	// 跨包调用必须用大写首字母的导出符号
	fmt.Println(strings.ToUpper("hi")) // strings.ToUpper 导出；strings 里的小写函数包外不可见
	// 本文件属于 package main，main 函数是入口（等价 Java 的 public static void main）
	// import 的别名/点导入/下划线导入见文件顶部 import 块（gh 里常见别名如 mypkg "path"）
}

// ──────────────────────────────────────────────────────────────────────────────
// 2. 变量、常量、类型
//   - var/const/type 可在包级声明；:= 只能在函数内。
//   - Python 对照：:= 像 x=1 的推断感，但左值至少一个新变量。
//   - 零值：数值0/bool false/string""/指针接口slice map chan func nil。
// ──────────────────────────────────────────────────────────────────────────────

var (
	host    = "api.github.com" // 推断 string
	timeout = 30               // 推断 int
	verbose bool              // 只给类型，零值 false
)

const (
	Read = iota // 0
	Write       // 1，重复上一行表达式
	Execute     // 2
)

type Celsius float64 // 新命名类型，与 float64 不同类型，需显式转换

func s02_vars() {
	header(2, "vars consts types")
	a := 10                 // 短声明，推断 int
	b, c := 20, "x"         // 多变量同时声明
	x := add(a, b)          // 接收函数返回值
	fmt.Println(a, b, c, x, host, timeout, verbose, Read, Write, Execute)

	var s string // 零值 ""
	var p *int   // 零值 nil
	fmt.Println(s == "", p == nil)
	_ = Celsius(36.5)
}

func add(a, b int) int { return a + b } // 同类型参数合并写

// ──────────────────────────────────────────────────────────────────────────────
// 3. 基本类型与转换（无隐式转换）
//   - Go 不会隐式 int->int64/float64，必须显式 T(v)。
// ──────────────────────────────────────────────────────────────────────────────
func s03_types_convert() {
	header(3, "types & conversion")
	var i int = 42
	// var f float64 = i   // 编译错误：不能隐式转换
	f := float64(i)               // 显式转换
	s := strconv.Itoa(i)          // int -> string "42"
	num, err := strconv.Atoi("07") // string -> int，返回 (值, 错误)
	fmt.Println(f, s, num, err)
	fmt.Printf("n=%d\n", i)
	const x = 100 // 无类型常量
	var f2 float64 = x // 常量按需适配
	fmt.Println(f2)
}

// ──────────────────────────────────────────────────────────────────────────────
// 4. 函数（多返回值、命名返回、变参、闭包、函数值）
//   - Java 对照：函数是一等值（赋值/传参/返回）。
//   - 多返回值惯例：(result, error)。
// ──────────────────────────────────────────────────────────────────────────────
func divmod(a, b int) (int, int) { return a / b, a % b }

// 命名返回值：返回变量已声明，return 可裸写
func parseHost(s string) (host string, port int, err error) {
	host = s
	port = 443
	return
}

// 变参函数：参数个数可变，内部是切片
func sum(nums ...int) int {
	total := 0
	for _, n := range nums { // range 返回 (index, value)，_ 丢弃 index
		total += n
	}
	return total
}

// 函数类型
type BinOp func(int, int) int

func apply(op BinOp, a, b int) int { return op(a, b) }

func s04_functions() {
	header(4, "functions")
	q, r := divmod(17, 5)
	fmt.Println(q, r)
	fmt.Println(sum(1, 2, 3), sum([]int{4, 5, 6}...)) // 逐个传 / slice... 展开

	base := 10
	add := func(x int) int { return x + base } // 闭包捕获 base
	fmt.Println(add(5))                         // 15
	mul := func(a, b int) int { return a * b }
	fmt.Println(apply(mul, 3, 4))

	// defer：LIFO，参数立即求值、延迟执行
	i := 1
	defer fmt.Println("  defer i =", i) // 打印 1（参数此刻求值）
	i = 99
	fmt.Println("  now i =", i) // 99

	h, p, e := parseHost("x")
	fmt.Println("  parsed", h, p, e)
}

// ──────────────────────────────────────────────────────────────────────────────
// 5. 控制流（if / for / switch）
//   - Go 只有 for（无 while/do-while）；switch 默认不贯穿。
//   - if/for/switch 都支持"初始化语句"。
// ──────────────────────────────────────────────────────────────────────────────
func s05_control_flow() {
	header(5, "control flow")
	if x := compute(); x > 0 { // x 只在 if/else 块内可见
		fmt.Println("  正", x)
	} else {
		fmt.Println("  非正", x)
	}

	for i := 0; i < 3; i++ { // C 风格
		fmt.Println("  for", i)
	}
	n := 0
	for n < 3 { // while 语义
		n++
	}

	items := []string{"a", "b", "c"}
	for idx, v := range items {
		fmt.Println("  range", idx, v)
	}

	switch day := "Sat"; day {
	case "Sat", "Sun": // 多值合并
		fmt.Println("  周末")
	default:
		fmt.Println("  工作日")
	}

	switch { // 无表达式 switch = 多分支 if
	case 1 > 2:
		fmt.Println("  不会到这")
	default:
		fmt.Println("  else 分支")
	}
}

func compute() int { return 5 }

// ──────────────────────────────────────────────────────────────────────────────
// 6. 切片与数组
//   - Java 对照：slice≈ArrayList；Python 对照：像 list 但元素类型固定。
//   - 核心：len/cap、底层数组共享、append 可能扩容换底层数组。
// ──────────────────────────────────────────────────────────────────────────────
func s06_slices() {
	header(6, "slices")
	var arr [3]int = [3]int{1, 2, 3} // 数组：长度是类型一部分
	s := []int{1, 2, 3}
	t := make([]int, 3)     // len=3
	u := make([]int, 3, 10) // len=3, cap=10
	fmt.Println(arr, s, t, u, len(u), cap(u))

	s = append(s, 4, 5)
	s = append(s, []int{6, 7}...)
	sub := s[1:4] // 左闭右开
	fmt.Println("  sub", sub)

	sub[0] = 99 // sub 共享 s 底层数组，改 sub 影响 s
	fmt.Println("  s after sub[0]=99:", s)

	dst := make([]int, len(sub))
	copy(dst, sub) // 独立拷贝
	fmt.Println("  copy", dst)

	var nilSlice []int // nil 切片
	empty := []int{}   // 非 nil 空切片
	fmt.Println("  nil==nil?", nilSlice == nil, "empty==nil?", empty == nil)
}

// ──────────────────────────────────────────────────────────────────────────────
// 7. map
//   - Java 对照：≈HashMap；Python 对照：≈dict。
//   - nil map 只读不能写（写会 panic）；读不存在的 key 返回零值不报错。
// ──────────────────────────────────────────────────────────────────────────────
func s07_maps() {
	header(7, "maps")
	m := map[string]int{"a": 1, "b": 2}
	m2 := make(map[string]int) // 可写空 map
	m2["x"] = 9
	fmt.Println(m, m2)

	v, ok := m["a"] // comma-ok：判断 key 是否存在
	fmt.Println("  v, ok:", v, ok)
	if _, ok := m["missing"]; !ok {
		fmt.Println("  missing: 不存在")
	}
	delete(m, "a")
	for k, v := range m { // 顺序随机
		fmt.Println("  range map", k, v)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// 8. 字符串、字节、rune
//   - Go 字符串是不可变字节序列（不是 rune 序列）。[]byte 转换会拷贝。
//   - range 字符串按 UTF-8 解码出 rune。
// ──────────────────────────────────────────────────────────────────────────────
func s08_strings_rune() {
	header(8, "strings bytes rune")
	s := "Hello, 世界"
	fmt.Println("  len(bytes)=", len(s), "rune count=", utf8.RuneCountInString(s))
	for i, r := range s { // i=字节下标, r=rune(int32)
		fmt.Printf("  %d:%c", i, r)
	}
	fmt.Println()

	b := []byte(s) // 转换会拷贝
	b[0] = 'h'
	fmt.Println("  ", string(b))

	fmt.Println("  ToUpper:", strings.ToUpper(s))
	fmt.Println("  Split:", strings.Split("a,b,c", ","))
	fmt.Println("  Join:", strings.Join([]string{"a", "b"}, "-"))

	raw := `line1
line2\n` // 反引号原始字符串：\n 不转义
	fmt.Println("  raw contains literal \\n:", strings.Contains(raw, `\n`))
}

// ──────────────────────────────────────────────────────────────────────────────
// 9. 指针
//   - C 对照：指针可取地址/解引用，但不能算术运算（安全）。
//   - 方法用指针接收者才能改原值；nil 指针解引用会 panic。
// ──────────────────────────────────────────────────────────────────────────────
type Counter struct{ n int }

func (c Counter) IncVal()  { c.n++ }  // 值接收者：改副本
func (c *Counter) IncPtr() { c.n++ } // 指针接收者：改原值

func bump(n *int) { *n++ }

func s09_pointers() {
	header(9, "pointers")
	x := 10
	bump(&x) // & 取地址
	fmt.Println("  x =", x)

	c := Counter{}
	c.IncVal()
	c.IncPtr()
	fmt.Println("  counter.n =", c.n)

	p := new(int) // new 返回 *int 指向零值
	*p = 42
	fmt.Println("  *p =", *p)
}

// ──────────────────────────────────────────────────────────────────────────────
// 10. 结构体与方法（组合优先于继承）
//   - Java 对照：struct≈DTO，方法≈实例方法（但 Go 把方法和数据分开定义）。
//   - 无继承，用嵌入（匿名字段）实现组合复用，方法被提升。
//   - struct tag（反引号）用反射读，json 包据此命名。
// ──────────────────────────────────────────────────────────────────────────────
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"` // 零值省略
	password string // 小写不导出，json 也不序列化
}

func (u User) Display() string       { return u.Name }       // 值接收者
func (u *User) SetName(n string)     { u.Name = n }          // 指针接收者

type Admin struct { // 嵌入
	User
	Role string
}

func s10_structs_methods() {
	header(10, "structs & methods")
	u := User{ID: 1, Name: "miao", Email: "x@y.com"}
	u.SetName("Miao") // 值上可调指针方法（Go 自动取址）
	fmt.Println("  ", u.Display())

	a := Admin{User: User{ID: 3, Name: "admin"}, Role: "root"}
	fmt.Println("  embedded:", a.Name, a.Display(), a.Role) // 字段和方法被提升
	a.SetName("admin2")
	fmt.Println("  after SetName:", a.Name)
}

// ──────────────────────────────────────────────────────────────────────────────
// 11. 接口（隐式实现、nil 接口陷阱）
//   - 不写 implements，类型实现了接口的全部方法就自动满足（鸭子类型+静态检查）。
//   - ⚠️ 接口 = (type, value) 两元组；即使 value 为 nil，只要 type 非 nil，接口就 != nil。
// ──────────────────────────────────────────────────────────────────────────────
type Stringer interface {
	String() string
}

type Age int

func (a Age) String() string { return fmt.Sprintf("%d years", a) } // Age 自动满足 Stringer

type Person struct{ Name string }

func (p Person) String() string { return "Person(" + p.Name + ")" }

func describe(s Stringer) { fmt.Println("  describe:", s.String()) }

func s11_interfaces() {
	header(11, "interfaces")
	describe(Age(18))
	describe(Person{"miao"})

	var anything any // any = interface{}，任意类型都满足
	anything = 42
	anything = "hi"
	fmt.Println("  any:", anything)

	// nil 接口陷阱
	var s Stringer // nil 接口：type=nil, value=nil
	var p *Person  // p == nil
	s = p          // 接口现在 (type=*Person, value=nil)，s != nil！
	fmt.Println("  s == nil?", s == nil) // false ← 经典坑
}

// ──────────────────────────────────────────────────────────────────────────────
// 12. 类型断言与 type switch
// ──────────────────────────────────────────────────────────────────────────────
func s12_type_assertion() {
	header(12, "type assertion & switch")
	var i any = "hello"

	s := i.(string)      // 单返回：失败 panic
	fmt.Println("  assert:", s)
	s2, ok := i.(string) // comma-ok 安全
	n, ok2 := i.(int)
	fmt.Println("  ", s2, ok, n, ok2)

	switch v := i.(type) {
	case string:
		fmt.Println("  type switch string:", v)
	case int:
		fmt.Println("  type switch int:", v)
	default:
		fmt.Println("  other", v)
	}
}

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

// ──────────────────────────────────────────────────────────────────────────────
// 15. 泛型（type parameters）
//   - Java 对照：泛型类似，但约束用接口表达，无通配符。
//   - 标准库 slices/maps 泛型包在 gh 里高频使用。
// ──────────────────────────────────────────────────────────────────────────────
func Map[T any, U any](in []T, fn func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

type Number interface {
	~int | ~int64 | ~float64 // ~T 表示底层类型
}

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

type MyInt int

func s15_generics() {
	header(15, "generics")
	doubled := Map([]int{1, 2, 3}, func(x int) int { return x * 2 })
	fmt.Println("  Map:", doubled)
	fmt.Println("  Sum:", Sum([]MyInt{1, 2, 3}))
}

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
	cancel2()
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

// ──────────────────────────────────────────────────────────────────────────────
// 19. struct tag 与 JSON
//   - Java 对照：tag≈Jackson @JsonProperty；Python 对照：≈pydantic alias。
// ──────────────────────────────────────────────────────────────────────────────
type Repo struct {
	Name          string `json:"name"`
	NameWithOwner string `json:"nameWithOwner"`
	IsPrivate     bool   `json:"isPrivate"`
	Description   string `json:"description,omitempty"` // 零值省略
	Stars         int    `json:"stars"`
	internal      string `json:"-"` // 不序列化
}

func s19_json_tags() {
	header(19, "json tags")
	r := Repo{Name: "cli", NameWithOwner: "cli/cli", Stars: 30000}
	b, _ := json.Marshal(r)
	fmt.Println("  marshal:", string(b)) // Description 被 omitempty 省略

	var got Repo
	_ = json.Unmarshal([]byte(`{"name":"x","nameWithOwner":"x/x","isPrivate":true,"stars":1}`), &got)
	fmt.Printf("  unmarshal: %+v\n", got)

	var anyJSON any
	_ = json.Unmarshal([]byte(`{"a":1,"b":[2,3]}`), &anyJSON)
	fmt.Printf("  any: %+v\n", anyJSON)
}

// ──────────────────────────────────────────────────────────────────────────────
// 20. I/O（io.Reader/Writer、os、bufio）
//   - io.Reader/Writer 是几乎所有 I/O 的统一抽象（文件/网络/压缩都实现它）。
// ──────────────────────────────────────────────────────────────────────────────
func s20_io() {
	header(20, "io")
	r := strings.NewReader("hello\nworld\n")
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadString('\n') // 读到换行
		line = strings.TrimRight(line, "\n")
		if line != "" || err == nil {
			fmt.Println("  line:", line)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
	}

	data, _ := io.ReadAll(strings.NewReader("abc"))
	fmt.Println("  ReadAll:", string(data))

	// 流式拷贝 Reader -> Writer
	io.Copy(os.Stdout, strings.NewReader("  to stdout via io.Copy\n"))
}

// ──────────────────────────────────────────────────────────────────────────────
// 21. HTTP + httpmock（用 stdlib 自造 RoundTripper 模拟，免真实网络）
//   - gh 用 pkg/httpmock 做 HTTP 打桩测试：换掉 http.Client.Transport，断言请求、返回预设响应。
//   - 这里用 stdlib 实现等价机制，可直接运行验证。
// ──────────────────────────────────────────────────────────────────────────────
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func s21_http() {
	header(21, "http & httpmock")
	stub := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, fmt.Errorf("want GET, got %s", req.Method)
		}
		if req.URL.Path != "/repos/cli/cli" {
			return nil, fmt.Errorf("want /repos/cli/cli, got %s", req.URL.Path)
		}
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader(`{"name":"cli","nameWithOwner":"cli/cli"}`)),
			Header:     make(http.Header),
		}, nil
	})
	client := &http.Client{Transport: stub}

	req, _ := http.NewRequest(http.MethodGet, "https://api.localhost/repos/cli/cli", nil)
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("  err:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("  status:", resp.StatusCode, "body:", string(body))
}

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
		got := add(c.a, c.b)
		if got != c.want {
			fmt.Printf("  FAIL %s: got %d want %d\n", c.name, got, c.want)
		} else {
			fmt.Printf("  PASS %s\n", c.name)
		}
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// 23. build tag / cgo / go:generate / lint（文件级，无法函数内演示，仅注释）
//   //go:build linux || darwin      —— 文件级条件编译
//   //go:generate go run gen.go     —— go generate 触发，生成代码
//   CGO_ENABLED=0 go build          —— 纯静态交叉编译
//   golangci-lint run ./... / go vet ./...  —— 静态检查
// ──────────────────────────────────────────────────────────────────────────────

// ──────────────────────────────────────────────────────────────────────────────
// 24. cobra 命令框架（读懂 gh 的关键）
//   - cobra.Command 是命令树；每节点有 Use/Short/Long/Run/RunE + Flags + 子命令。
//   - RunE 返回 error；SilenceErrors/SilenceUsage=true 让 gh 自己处理错误。
//   - 这里用 SetArgs 模拟命令行参数，使 Execute 可运行可验证。
// ──────────────────────────────────────────────────────────────────────────────
func s24_cobra() {
	header(24, "cobra")
	var env string
	root := &cobra.Command{
		Use:           "ops",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	deploy := &cobra.Command{
		Use:  "deploy <app>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("  deploy %s to %s\n", args[0], env)
			return nil
		},
	}
	deploy.Flags().StringVarP(&env, "env", "e", "prod", "target environment")
	root.AddCommand(deploy)
	root.SetArgs([]string{"deploy", "billing", "-e", "staging"})
	_ = root.Execute()
}

// ──────────────────────────────────────────────────────────────────────────────
// 25. gh 三件套（Factory/Options+NewCmdX+runX）—— 写自己运维 CLI 的范本
//   - runF func(*Options) error 是测试钩子：测试时传 mock 跳过真实逻辑，只验 flag 解析。
//   - 这套约定是 gh 全工程可测试性的根基。
// ──────────────────────────────────────────────────────────────────────────────
type DeployOptions struct {
	App string
	Env string
}

func NewCmdDeploy(runF func(*DeployOptions) error) *cobra.Command {
	opts := &DeployOptions{}
	cmd := &cobra.Command{
		Use:  "deploy <app>",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts.App = args[0]
			if runF != nil {
				return runF(opts) // 测试钩子
			}
			return deployRun(opts) // 正式逻辑
		},
	}
	cmd.Flags().StringVarP(&opts.Env, "env", "e", "prod", "target environment")
	return cmd
}

func deployRun(opts *DeployOptions) error {
	fmt.Printf("  deployRun: app=%s env=%s\n", opts.App, opts.Env)
	return nil
}

func s25_gh_three_piece() {
	header(25, "gh three-piece")
	// 正式执行
	root := &cobra.Command{Use: "ops", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(NewCmdDeploy(nil))
	root.SetArgs([]string{"deploy", "billing", "-e", "prod"})
	_ = root.Execute()

	// 测试模式：传 runF 捕获 opts，不打真实逻辑（gh 测试的精髓）
	var captured *DeployOptions
	testRoot := &cobra.Command{Use: "ops", SilenceErrors: true, SilenceUsage: true}
	testRoot.AddCommand(NewCmdDeploy(func(o *DeployOptions) error {
		captured = o
		return nil
	}))
	testRoot.SetArgs([]string{"deploy", "x", "-e", "dev"})
	_ = testRoot.Execute()
	fmt.Printf("  test captured opts: %+v\n", captured)
}

// ──────────────────────────────────────────────────────────────────────────────
// 附录：fmt 动词速查（无代码，注释）
//   %v 默认 / %+v 带字段名 / %#v Go语法 / %d %s %t %f %x %q %p %T %% / %w 仅 Errorf 包装错误 / %[1]s 按序号取参数
//
// 真实测试文件约定（不在本文件演示，但 gh 全用）：
//   文件名 xxx_test.go，函数 func TestXxx(t *testing.T)，包内即可 go test。
// ──────────────────────────────────────────────────────────────────────────────
