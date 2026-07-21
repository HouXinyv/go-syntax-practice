// 主题 3：类型系统（指针 / 结构体与方法 / 接口 / 类型断言）  节 9-12
package main

import "fmt"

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

func (u User) Display() string   { return u.Name }   // 值接收者
func (u *User) SetName(n string) { u.Name = n }      // 指针接收者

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
