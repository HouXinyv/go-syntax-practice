// 主题 7：序列化与 I/O（struct tag 与 JSON / I/O / HTTP+httpmock）  节 19-21
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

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
