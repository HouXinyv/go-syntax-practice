// Package main: Go 语法对照手册 · 背写版（只有注释 + 可编译空壳）
//
// 用法：本文件保留了所有 类型/接口/常量声明 与 函数签名（脚手架），但函数体全部掏空。
//      你的任务：逐个把函数体实现出来，使 go run ./comments-only 的输出与 with-code 一致。
//      每实现一个函数，删掉它的 `// TODO` 与 `[TODO] implement` 占位行，go run 看输出对照。
//      需要新包时自行加 import（Go 不允许未使用 import，编译会报错——这本身也是练习）。
//
// 验证：go run ./comments-only  ↔  go run ./with-code   输出应一致（节 7/18 顺序可能不同，属正常）。
package main

import (
	"context"  // doWork 签名用到
	"errors"  // ErrNotFound 哨兵用到
	"fmt"     // header + 占位打印用到
	"net/http" // roundTripFunc 类型用到

	"github.com/spf13/cobra" // NewCmdDeploy 签名用到
)

// ──────────────────────────────────────────────────────────────────────────────
// 0. 心智模型：编译型/静态类型/GC/原生并发/显式错误/无继承/可见性靠首字母大小写。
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
	fmt.Println("\n=== 全部节演示完成 ===")
}

// 标题打印小工具（已实现，无需改）
func header(n int, title string) {
	fmt.Printf("\n--- %02d %s ---\n", n, title)
}

// ──────────────────────────────────────────────────────────────────────────────
// 1. 包与模块
//   练习：跨包调用导出符号。提示——strings.ToUpper 是导出的；调用它打印大写的 "hi"。
//   记得 import "strings"（实现时再加，否则未使用 import 会编译失败）。
// ──────────────────────────────────────────────────────────────────────────────
func s01_packages() {
	header(1, "packages")
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 2. 变量、常量、类型
//   练习：包级 var 分组（推断/只给类型）、const+iota 枚举、新命名类型、函数内 := 多变量、零值判断。
// ──────────────────────────────────────────────────────────────────────────────

var (
	host    = "api.github.com"
	timeout = 30
	verbose bool
)

const (
	Read = iota
	Write
	Execute
)

type Celsius float64

func s02_vars() {
	header(2, "vars consts types")
	// TODO: a:=10; b,c:=20,"x"; x:=add(a,b); 打印 a b c x host timeout verbose Read Write Execute
	// TODO: var s string; var p *int; 打印 s=="" 和 p==nil
	fmt.Println("  [TODO] implement")
}

func add(a, b int) int { // 同类型参数合并写
	// TODO
	return 0
}

// ──────────────────────────────────────────────────────────────────────────────
// 3. 基本类型与转换（无隐式转换）
//   练习：int->float64 显式转换；strconv.Itoa/Atoi；%d 格式化；无类型常量适配。
// ──────────────────────────────────────────────────────────────────────────────
func s03_types_convert() {
	header(3, "types & conversion")
	// TODO: var i int=42; f:=float64(i); s:=strconv.Itoa(i); num,err:=strconv.Atoi("07")
	// TODO: 打印 f s num err；Printf("n=%d\n", i)；const x=100; var f2 float64=x; 打印 f2
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 4. 函数（多返回值、命名返回、变参、闭包、函数值、defer 立即求值）
// ──────────────────────────────────────────────────────────────────────────────
func divmod(a, b int) (int, int) {
	// TODO: return a/b, a%b
	return 0, 0
}

// 命名返回值：返回变量已声明，return 可裸写
func parseHost(s string) (host string, port int, err error) {
	// TODO: host=s; port=443; return
	return
}

// 变参函数
func sum(nums ...int) int {
	// TODO: range nums 求和
	return 0
}

type BinOp func(int, int) int

func apply(op BinOp, a, b int) int {
	// TODO
	return 0
}

func s04_functions() {
	header(4, "functions")
	// TODO: q,r:=divmod(17,5); 打印 q r
	// TODO: sum(1,2,3) 和 sum([]int{4,5,6}...) 各打印一次
	// TODO: 闭包 add 捕获 base:=10，打印 add(5) 应得 15
	// TODO: mul:=func(a,b int)int{return a*b}; apply(mul,3,4) 打印 12
	// TODO: defer 打印 i：i:=1; defer fmt.Println("  defer i =",i); i=99; fmt.Println("  now i =",i)
	// TODO: h,p,e:=parseHost("x"); 打印
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 5. 控制流（if/for/switch）
//   练习：if 带初始化语句；for 三种；range 三种取法；switch 多值合并+不贯穿；无表达式 switch。
// ──────────────────────────────────────────────────────────────────────────────
func s05_control_flow() {
	header(5, "control flow")
	// TODO: if x:=compute(); x>0 {...} else {...}
	// TODO: for C 风格 0..2；for n<3；range items
	// TODO: switch day:="Sat"; case "Sat","Sun"; default
	// TODO: 无表达式 switch
	fmt.Println("  [TODO] implement")
}

func compute() int {
	// TODO: return 5
	return 0
}

// ──────────────────────────────────────────────────────────────────────────────
// 6. 切片与数组
//   练习：数组 [3]int；切片字面量；make(len)/make(len,cap)；append+展开；[low:high]；共享底层；copy；nil vs 空。
// ──────────────────────────────────────────────────────────────────────────────
func s06_slices() {
	header(6, "slices")
	// TODO: 按 with-code 实现，打印 arr s t u len(u) cap(u)
	// TODO: append 4,5 和 []int{6,7}...；sub:=s[1:4]；sub[0]=99 改 s；copy；nil/empty 比较
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 7. map
//   练习：字面量初始化；make 空 map；comma-ok 读；delete；range（顺序随机）。
// ──────────────────────────────────────────────────────────────────────────────
func s07_maps() {
	header(7, "maps")
	// TODO: m:=map[string]int{"a":1,"b":2}; m2:=make(...); m2["x"]=9; 打印
	// TODO: v,ok:=m["a"]；判 missing；delete；range
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 8. 字符串、字节、rune
//   练习：len(字节) vs RuneCount；range 字符串得 (字节下标,rune)；[]byte 转换；strings 包；原始字符串。
// ──────────────────────────────────────────────────────────────────────────────
func s08_strings_rune() {
	header(8, "strings bytes rune")
	// TODO: s:="Hello, 世界"; len 与 utf8.RuneCountInString
	// TODO: range 打印 i:r；[]byte 转换改首字母；strings.ToUpper/Split/Join
	// TODO: 原始字符串反引号，验证 \n 不转义
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 9. 指针
//   练习：&/* ；值接收者改副本 vs 指针接收者改原值；new。
// ──────────────────────────────────────────────────────────────────────────────
type Counter struct{ n int }

func (c Counter) IncVal()  { /* TODO: c.n++ */ }

func (c *Counter) IncPtr() { /* TODO: c.n++ */ }

func bump(n *int) {
	// TODO: *n++
}

func s09_pointers() {
	header(9, "pointers")
	// TODO: x:=10; bump(&x); 打印 x 应 11
	// TODO: c:=Counter{}; c.IncVal(); c.IncPtr(); 打印 c.n 应 1
	// TODO: p:=new(int); *p=42; 打印 *p
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 10. 结构体与方法（嵌入、struct tag、值/指针接收者）
// ──────────────────────────────────────────────────────────────────────────────
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	password string `json:"-"`
}

func (u User) Display() string   { /* TODO: return u.Name */ return "" }

func (u *User) SetName(n string) { /* TODO: u.Name = n */ }

type Admin struct {
	User
	Role string
}

func s10_structs_methods() {
	header(10, "structs & methods")
	// TODO: u:=User{ID:1,Name:"miao",Email:"x@y.com"}; u.SetName("Miao"); 打印 u.Display()
	// TODO: a:=Admin{User:User{ID:3,Name:"admin"},Role:"root"}; 打印 a.Name a.Display() a.Role
	// TODO: a.SetName("admin2"); 打印 a.Name
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 11. 接口（隐式实现、nil 接口陷阱）
//   练习：定义 Stringer；Age/Person 各实现 String() 自动满足；any；nil 接口 != nil 的坑。
// ──────────────────────────────────────────────────────────────────────────────
type Stringer interface {
	String() string
}

type Age int

func (a Age) String() string { /* TODO: return fmt.Sprintf("%d years", a) */ return "" }

type Person struct{ Name string }

func (p Person) String() string { /* TODO: return "Person(" + p.Name + ")" */ return "" }

func describe(s Stringer) {
	// TODO: fmt.Println("  describe:", s.String())
}

func s11_interfaces() {
	header(11, "interfaces")
	// TODO: describe(Age(18)); describe(Person{"miao"})
	// TODO: var anything any; 赋值 42 和 "hi"; 打印
	// TODO: nil 接口陷阱：var s Stringer; var p *Person; s=p; 打印 s==nil（应为 false）
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 12. 类型断言与 type switch
// ──────────────────────────────────────────────────────────────────────────────
func s12_type_assertion() {
	header(12, "type assertion & switch")
	// TODO: var i any="hello"
	// TODO: s:=i.(string) 单返回；s2,ok:=i.(string)；n,ok2:=i.(int)
	// TODO: type switch: case string / case int / default
	fmt.Println("  [TODO] implement")
}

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

// ──────────────────────────────────────────────────────────────────────────────
// 15. 泛型（type parameters、约束 ~T、comparable）
//   练习：泛型函数 Map/Sum；自定义约束 Number。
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

// ──────────────────────────────────────────────────────────────────────────────
// 16. context（取消/超时/值）
//   练习：WithTimeout+defer cancel；doWork 用 select 监听 ctx.Done()；WithValue。
// ──────────────────────────────────────────────────────────────────────────────
func doWork(ctx context.Context, name string) error {
	// TODO: select { case <-time.After(50ms): 打印 done; case <-ctx.Done(): return ctx.Err() }
	return nil
}

func s16_context() {
	header(16, "context")
	// TODO: WithTimeout(10ms) + defer cancel(); err:=doWork(ctx,"job"); 打印 err
	// TODO: WithCancel + go doWork + cancel2; sleep
	// TODO: WithValue("reqID","abc-123"); 打印 ctx.Value
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 17. goroutine 与 channel
//   练习：无缓冲 channel；缓冲 channel；close+range；select 超时。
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
// ──────────────────────────────────────────────────────────────────────────────
func s18_sync() {
	header(18, "sync")
	// TODO: WaitGroup 起 3 个 worker 打印 i
	// TODO: Mutex 保护并发写 map
	// TODO: sync.Once 只初始化一次
	// TODO: atomic.AddInt64/LoadInt64
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 19. struct tag 与 JSON
//   练习：Marshal（omitempty 生效）；Unmarshal 到 struct；解码到 any。
// ──────────────────────────────────────────────────────────────────────────────
type Repo struct {
	Name          string `json:"name"`
	NameWithOwner string `json:"nameWithOwner"`
	IsPrivate     bool   `json:"isPrivate"`
	Description   string `json:"description,omitempty"`
	Stars         int    `json:"stars"`
	internal      string `json:"-"`
}

func s19_json_tags() {
	header(19, "json tags")
	// TODO: r:=Repo{Name:"cli",NameWithOwner:"cli/cli",Stars:30000}; json.Marshal; 打印
	// TODO: Unmarshal 一段 JSON 到 Repo；%+v 打印
	// TODO: Unmarshal 到 any；%+v 打印
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 20. I/O（bufio 按行读、io.ReadAll、io.Copy）
// ──────────────────────────────────────────────────────────────────────────────
func s20_io() {
	header(20, "io")
	// TODO: strings.NewReader("hello\nworld\n"); bufio.NewReader; ReadString('\n') 循环到 io.EOF
	// TODO: io.ReadAll(strings.NewReader("abc")); 打印
	// TODO: io.Copy(os.Stdout, strings.NewReader("  to stdout via io.Copy\n"))
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 21. HTTP + httpmock（stdlib 自造 RoundTripper 模拟）
//   练习：定义 roundTripFunc 类型实现 RoundTrip；断言 Method/Path；返回预设 Response。
// ──────────────────────────────────────────────────────────────────────────────
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	// TODO: return f(req)
	return nil, nil
}

func s21_http() {
	header(21, "http & httpmock")
	// TODO: stub:=roundTripFunc(func(req){断言 GET + /repos/cli/cli; 返回 200 + body})
	// TODO: client:=&http.Client{Transport:stub}; NewRequest GET; Do; ReadAll; 打印 status+body
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 22. 测试（table-driven，演示逻辑）
//   练习：定义 tc struct；cases 切片；range 调 add 比对 want，PASS/FAIL 打印。
// ──────────────────────────────────────────────────────────────────────────────
func s22_testing() {
	header(22, "testing")
	// TODO: type tc struct{name string; a,b,want int}; cases:=[]tc{{...}}
	// TODO: range cases: got:=add(c.a,c.b); PASS/FAIL 打印
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 23. build tag / cgo / go:generate / lint（文件级，仅注释，无函数体）
//   //go:build linux || darwin      —— 文件级条件编译
//   //go:generate go run gen.go     —— go generate 触发
//   CGO_ENABLED=0 go build          —— 纯静态交叉编译
//   golangci-lint run ./... / go vet ./...
// ──────────────────────────────────────────────────────────────────────────────

// ──────────────────────────────────────────────────────────────────────────────
// 24. cobra 命令框架
//   练习：root+deploy 子命令；StringVarP 绑 env；SetArgs 模拟参数；Execute。
// ──────────────────────────────────────────────────────────────────────────────
func s24_cobra() {
	header(24, "cobra")
	// TODO: var env string; root:=&cobra.Command{Use:"ops",SilenceErrors:true,SilenceUsage:true}
	// TODO: deploy:=&cobra.Command{Use:"deploy <app>",Args:cobra.ExactArgs(1),RunE:打印}
	// TODO: deploy.Flags().StringVarP(&env,"env","e","prod","...")
	// TODO: root.AddCommand(deploy); root.SetArgs([]string{"deploy","billing","-e","staging"}); root.Execute()
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 25. gh 三件套（Options + NewCmdX(runF) + runX）
//   练习：DeployOptions；NewCmdDeploy 构造 cobra.Command，RunE 里填 opts.App、判 runF、否则 deployRun；
//        s25 里正式执行一次 + 测试模式（传 runF 捕获 opts）执行一次。
// ──────────────────────────────────────────────────────────────────────────────
type DeployOptions struct {
	App string
	Env string
}

func NewCmdDeploy(runF func(*DeployOptions) error) *cobra.Command {
	// TODO: opts:=&DeployOptions{}; cmd:=&cobra.Command{Use:"deploy <app>",Args:cobra.ExactArgs(1),
	//   RunE: func(c,args){ opts.App=args[0]; if runF!=nil {return runF(opts)}; return deployRun(opts) }}
	// TODO: cmd.Flags().StringVarP(&opts.Env,"env","e","prod","..."); return cmd
	return &cobra.Command{}
}

func deployRun(opts *DeployOptions) error {
	// TODO: fmt.Printf("  deployRun: app=%s env=%s\n", opts.App, opts.Env)
	return nil
}

func s25_gh_three_piece() {
	header(25, "gh three-piece")
	// TODO: 正式：root:=&cobra.Command{Use:"ops",...}; AddCommand(NewCmdDeploy(nil));
	//       SetArgs([]string{"deploy","billing","-e","prod"}); Execute()
	// TODO: 测试模式：var captured *DeployOptions; testRoot.AddCommand(NewCmdDeploy(func(o){captured=o;return nil}));
	//       SetArgs([]string{"deploy","x","-e","dev"}); Execute(); 打印 captured
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 附录：fmt 动词速查（注释）
//   %v %+v %#v %d %s %t %f %x %q %p %T %% %w %[1]s
//   真实测试约定：文件 xxx_test.go，函数 func TestXxx(t *testing.T)，go test。
// ──────────────────────────────────────────────────────────────────────────────
