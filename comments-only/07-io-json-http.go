// 主题 7：序列化与 I/O（JSON/IO/HTTP+httpmock）  节 19-21  —— 背写版
package main

import (
	"fmt"
	"net/http"
)

// ──────────────────────────────────────────────────────────────────────────────
// 19. struct tag 与 JSON
//   练习：Marshal（omitempty 生效）；Unmarshal 到 struct；解码到 any。
//   记得 import "encoding/json"。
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
//   记得 import "bufio" "io" "os" "strings"。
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
//   记得补充 import "io" "strings"（net/http 已导入）。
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
