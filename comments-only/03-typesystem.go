// 主题 3：类型系统（指针/结构体方法/接口/类型断言）  节 9-12  —— 背写版
package main

import "fmt"

// ──────────────────────────────────────────────────────────────────────────────
// 9. 指针
//   练习：&/* ；值接收者改副本 vs 指针接收者改原值；new。
// ──────────────────────────────────────────────────────────────────────────────
type Counter struct{ n int }

func (c Counter) IncVal() { /* TODO: c.n++ */ }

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

func (u User) Display() string { /* TODO: return u.Name */ return "" }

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
//   练习：Stringer 接口；Age/Person 各实现 String() 自动满足；any；nil 接口 != nil 的坑。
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
