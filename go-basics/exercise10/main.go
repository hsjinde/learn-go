// 練習題 10：寫出 GET /files 和 GET /stats 兩支 API
//
// 1. 幫 File 加上 JSON tag：path、size、ext
// 2. 定義 struct Stats，JSON 欄位：count（int）、total_size（int64）、by_ext（map[string]int）
// 3. 寫 writeJSON(w, status, v) 小工具：設定 Content-Type → WriteHeader → json.NewEncoder(w).Encode(v)
// 4. handler：
//      GET /files          → 回傳全部檔案的 JSON 陣列
//      GET /files?ext=.pdf → 只回傳該副檔名的檔案；沒有符合的要回傳 []，不是 null
//      GET /stats          → 回傳 Stats
// 5. 用 http.NewServeMux 註冊路由（"GET /files"、"GET /stats"）
// 6. main 用 httptest.NewServer(mux) 開臨時伺服器，依序對下面 4 個路徑發 GET，
//    印出「GET 路徑 → 狀態碼 回應內容」（回應內容用 strings.TrimSpace 去掉結尾換行）
//    記得 resp.Body.Close()
//
// 預期輸出：
//    GET /files?ext=.pdf → 200 [{"path":"docs/規格書.pdf","size":2048,"ext":".pdf"},{"path":"docs/報價單.pdf","size":4096,"ext":".pdf"}]
//    GET /files?ext=.docx → 200 []
//    GET /stats → 200 {"count":4,"total_size":6328,"by_ext":{".md":1,".pdf":2,".txt":1}}
//    GET /nope → 404 404 page not found
//
// 加碼：仿照第 10 課，加一個 serve 模式，真的開在 :8080，用 curl.exe 打打看
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise10
//    go vet ./...
//    gofmt -l .

package main

// File 檔案資訊（TODO：加上 JSON tag）
type File struct {
	Path string
	Size int64
	Ext  string
}

// 假資料：之後的專案會從 SQLite 讀
var files = []File{
	{Path: "docs/規格書.pdf", Size: 2048, Ext: ".pdf"},
	{Path: "notes/待辦.md", Size: 120, Ext: ".md"},
	{Path: "docs/報價單.pdf", Size: 4096, Ext: ".pdf"},
	{Path: "notes/readme.txt", Size: 64, Ext: ".txt"},
}

func main() {
	paths := []string{"/files?ext=.pdf", "/files?ext=.docx", "/stats", "/nope"}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_ = paths

	// TODO: 從這裡開始寫
	// 提示：用到 encoding/json、fmt、io、net/http、net/http/httptest、strings 時，記得加到 import
}
