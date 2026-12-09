// 雾中书 · 本地阅读器（Windows 桌面外壳）
//
// 用法：双击 雾中书.exe  →  自动在默认浏览器打开 http://127.0.0.1:8756
// 书稿与阅读进度保存在浏览器本地（IndexedDB / localStorage），不上传任何数据。
// 想退出：关掉这个黑色命令行窗口即可。
//
// 编译（在任意平台交叉编译到 Windows）：
//   go build -trimpath -ldflags "-s -w" -o 雾中书.exe
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"
)

//go:embed app.html
var appHTML []byte

func main() {
	port := flag.Int("port", 8756, "监听端口")
	flag.Parse()

	// 已经开着就直接把浏览器叫起来，不重复开第二个
	for p := *port; p < *port+10; p++ {
		if alive(p) {
			open(fmt.Sprintf("http://127.0.0.1:%d", p))
			fmt.Printf("已经在运行：http://127.0.0.1:%d\n", p)
			time.Sleep(1500 * time.Millisecond)
			return
		}
	}

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Println("端口被占用，换个端口再试：雾中书.exe -port 8760")
		fmt.Println(err)
		waitExit()
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/__ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("wuzhongshu-ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(appHTML)
	})

	url := "http://" + addr
	fmt.Println("┌──────────────────────────────────────────┐")
	fmt.Println("│  雾中书 · 本地阅读器                     │")
	fmt.Println("└──────────────────────────────────────────┘")
	fmt.Printf("  地址：%s\n", url)
	fmt.Println("  书稿和进度都存在本机浏览器里，不联网、不上传。")
	fmt.Println("  关掉这个窗口 = 退出程序。")
	fmt.Println()
	fmt.Println("  如果浏览器没有自动打开，把上面的地址粘到浏览器里。")

	go func() { time.Sleep(300 * time.Millisecond); open(url) }()

	srv := &http.Server{Handler: mux}
	if err := srv.Serve(ln); err != nil {
		fmt.Println("服务异常退出：", err)
		waitExit()
	}
}

func alive(port int) bool {
	c := http.Client{Timeout: 400 * time.Millisecond}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/__ping", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	buf := make([]byte, 16)
	n, _ := resp.Body.Read(buf)
	return string(buf[:n]) == "wuzhongshu-ok"
}

func open(url string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}

func waitExit() {
	fmt.Println("按回车退出…")
	var s string
	_, _ = fmt.Scanln(&s)
	os.Exit(0)
}