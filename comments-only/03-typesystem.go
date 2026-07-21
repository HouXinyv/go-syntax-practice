// 主题 3：类型系统（指针/结构体方法/接口/类型断言）  节 9-12  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 9. 指针
//   练习（在此文件写声明）：
//     type Counter struct{ n int }
//     func (c Counter) IncVal()  { c.n++ }   // 值接收者：改副本
//     func (c *Counter) IncPtr() { c.n++ }   // 指针接收者：改原值
//     func bump(n *int) { *n++ }
//   s09 函数体：x:=10; bump(&x)（& 取地址）→ x 变 11; c:=Counter{}; c.IncVal(); c.IncPtr() → c.n=1;
//             p:=new(int); *p=42。
// ──────────────────────────────────────────────────────────────────────────────
func s09_pointers() {
	// TODO: 实现本节。记得 import "fmt"。
}

// ──────────────────────────────────────────────────────────────────────────────
// 10. 结构体与方法（嵌入、struct tag、值/指针接收者）
//   练习（在此文件写声明）：
//     type User struct {
//       ID int `json:"id"`; Name string `json:"name"`
//       Email string `json:"email,omitempty"`; password string `json:"-"`
//     }
//     func (u User) Display() string { return u.Name }       // 值接收者
//     func (u *User) SetName(n string) { u.Name = n }       // 指针接收者
//     type Admin struct { User; Role string }               // 嵌入，字段/方法被提升
//   s10 函数体：u:=User{...}; u.SetName("Miao"); 打印 u.Display();
//             a:=Admin{User:User{...},Role:"root"}; 打印 a.Name a.Display() a.Role; a.SetName("admin2")。
// ──────────────────────────────────────────────────────────────────────────────
func s10_structs_methods() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 11. 接口（隐式实现、nil 接口陷阱）
//   练习（在此文件写声明）：
//     type Stringer interface { String() string }
//     type Age int;          func (a Age) String() string { return fmt.Sprintf("%d years", a) }
//     type Person struct{Name string}; func (p Person) String() string { return "Person(" + p.Name + ")" }
//     func describe(s Stringer) { fmt.Println("  describe:", s.String()) }
//   s11 函数体：describe(Age(18)); describe(Person{"miao"});
//             var anything any; 赋值 42 和 "hi";
//             nil 接口陷阱：var s Stringer; var p *Person; s=p; 打印 s==nil（应为 false）。
// ──────────────────────────────────────────────────────────────────────────────
func s11_interfaces() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 12. 类型断言与 type switch
//   练习：var i any="hello"; s:=i.(string) 单返回（失败 panic）; s2,ok:=i.(string) comma-ok;
//        type switch: switch v := i.(type) { case string: ...; case int: ...; default: ... }
// ──────────────────────────────────────────────────────────────────────────────
func s12_type_assertion() {
	// TODO: 实现本节。
}
