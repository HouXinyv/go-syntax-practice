// 主题 7：序列化与 I/O（JSON/IO/HTTP+httpmock）  节 19-21  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 19. struct tag 与 JSON
//   练习（在此文件写声明）：
//     type Repo struct {
//       Name string `json:"name"`; NameWithOwner string `json:"nameWithOwner"`
//       IsPrivate bool `json:"isPrivate"`; Description string `json:"description,omitempty"`
//       Stars int `json:"stars"`; internal string `json:"-"`
//     }
//   s19 函数体：r:=Repo{Name:"cli",NameWithOwner:"cli/cli",Stars:30000}; json.Marshal; 打印（Description 被 omitempty 省略）;
//     Unmarshal 一段 JSON 到 Repo; %+v 打印; Unmarshal 到 any; %+v 打印。
//   提示：import "fmt" "encoding/json"。
// ──────────────────────────────────────────────────────────────────────────────
func s19_json_tags() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 20. I/O（bufio 按行读、io.ReadAll、io.Copy）
//   练习：strings.NewReader("hello\nworld\n"); bufio.NewReader; ReadString('\n') 循环到 io.EOF;
//        io.ReadAll(strings.NewReader("abc")); 打印;
//        io.Copy(os.Stdout, strings.NewReader("  to stdout via io.Copy\n"))。
//   提示：import "fmt" "bufio" "io" "os" "strings"。
// ──────────────────────────────────────────────────────────────────────────────
func s20_io() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 21. HTTP + httpmock（stdlib 自造 RoundTripper 模拟）
//   练习（在此文件写声明）：
//     type roundTripFunc func(req *http.Request) (*http.Response, error)
//     func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
//   s21 函数体：stub:=roundTripFunc(func(req){断言 GET + /repos/cli/cli; 返回 200 + body JSON});
//     client:=&http.Client{Transport:stub}; NewRequest GET; Do; ReadAll; 打印 status+body。
//   提示：import "fmt" "io" "net/http" "strings"。
// ──────────────────────────────────────────────────────────────────────────────
func s21_http() {
	// TODO: 实现本节。
}
