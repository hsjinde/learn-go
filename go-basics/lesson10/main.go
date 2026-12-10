// 第 10 課：net/http、JSON
//
// 【為什麼這樣設計】
//   Python 寫 API 通常要裝 Flask / FastAPI；Go 的標準庫 net/http 就能直接上線，
//   Go 1.22 起路由還支援「方法 + 路徑參數」（"GET /files/{id}"），小專案不需要框架。
//   JSON 用 encoding/json：靠 struct 的「tag」（`json:"path"`）決定欄位在 JSON 裡的名字，
//   只有「大寫開頭（匯出）」的欄位會被輸出 —— 第 7 課的大小寫規則在這裡又出現了。
//   每個請求會在自己的 goroutine 裡執行（第 9 課），所以共用資料要上鎖。
//
// 【在 nas-doc-search 哪裡會用到】
//   階段 1 的 GET /files：把 SQLite 裡的檔案清單轉成 JSON 回傳；
//   之後的搜尋 API（POST /search）也是同樣的寫法。
//
// 執行方式（在 go-basics 底下）：
//   go run ./lesson10          ← 示範模式：自己開伺服器、自己打 API、印出結果後結束
//   go run ./lesson10 serve    ← 真的開在 http://localhost:8080，按 Ctrl+C 結束
//     另開一個 PowerShell 測試：
//       curl.exe http://localhost:8080/files
//       curl.exe http://localhost:8080/files/2
//       curl.exe -X POST http://localhost:8080/files -H "Content-Type: application/json" -d '{"path":"new.md","size":10}'
//     （上面是 PowerShell 7 的寫法；舊版 Windows PowerShell 5.1 的雙引號要寫成 \"）

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ===== 1. struct tag：控制 JSON 欄位名稱 =====
// Python（pydantic）：
//
//	class File(BaseModel):
//	    id: int
//	    path: str
//	    size: int
//	    mod_time: datetime
type File struct {
	ID      int       `json:"id"`
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
	Hash    string    `json:"hash,omitempty"` // omitempty：值是零值（""）時不輸出這個欄位
	secret  string    // 小寫 → JSON 完全看不到
}

// ===== 2. 用 struct 包住共用資料 + 鎖 =====
type server struct {
	mu     sync.Mutex
	files  []File
	nextID int
}

func newServer() *server {
	t := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	return &server{
		files: []File{
			{ID: 1, Path: "docs/規格書.pdf", Size: 2048, ModTime: t, Hash: "aaa", secret: "x"},
			{ID: 2, Path: "notes/待辦.md", Size: 120, ModTime: t},
		},
		nextID: 3,
	}
}

// writeJSON 共用的小工具：設定 header、狀態碼，再把資料轉成 JSON 寫出去
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("寫出 JSON 失敗：", err)
	}
}

// ===== 3. handler：func(w http.ResponseWriter, r *http.Request) =====
// Flask：@app.get("/files")  def list_files(): return jsonify(files)
func (s *server) listFiles(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 查詢參數：/files?ext=.pdf  → r.URL.Query().Get("ext")（Flask 的 request.args.get）
	ext := r.URL.Query().Get("ext")
	out := []File{} // 用 []File{} 而不是 nil：沒資料時 JSON 輸出 [] 而不是 null
	for _, f := range s.files {
		if ext == "" || strings.HasSuffix(strings.ToLower(f.Path), ext) {
			out = append(out, f)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) getFile(w http.ResponseWriter, r *http.Request) {
	// 路徑參數：路由寫 {id}，用 r.PathValue("id") 取出（字串）
	id, err := strconv.Atoi(r.PathValue("id")) // 字串轉 int，像 Python 的 int("2")，但會回傳 error
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id 必須是數字"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.files {
		if f.ID == id {
			writeJSON(w, http.StatusOK, f)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "找不到檔案"})
}

func (s *server) createFile(w http.ResponseWriter, r *http.Request) {
	// 只定義需要的欄位，讀進來再組成 File
	var req struct {
		Path string `json:"path"`
		Size int64  `json:"size"`
	}
	// Python：data = request.get_json()
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON 格式錯誤：" + err.Error()})
		return
	}
	if req.Path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path 不能是空的"})
		return
	}
	s.mu.Lock()
	f := File{ID: s.nextID, Path: req.Path, Size: req.Size, ModTime: time.Now().UTC()}
	s.nextID++
	s.files = append(s.files, f)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, f)
}

// ===== 4. 路由：Go 1.22+ 可以寫「方法 + 路徑」=====
func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /files", s.listFiles)
	mux.HandleFunc("GET /files/{id}", s.getFile)
	mux.HandleFunc("POST /files", s.createFile)
	return mux
}

// 示範用：發一個請求並印出結果
func call(baseURL, method, path, body string) {
	req, err := http.NewRequest(method, baseURL+path, strings.NewReader(body))
	if err != nil {
		fmt.Println("建立請求失敗：", err)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("請求失敗：", err)
		return
	}
	defer resp.Body.Close() // 回應的 Body 一定要關
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("讀取回應失敗：", err)
		return
	}
	fmt.Printf("%s %s → %d\n  %s", method, path, resp.StatusCode, data)
}

func main() {
	// ===== 5. JSON 編碼 / 解碼（不用開伺服器也能用）=====
	fmt.Println("== 5. json.Marshal / json.Unmarshal ==")
	f := File{ID: 9, Path: "a.pdf", Size: 10, secret: "看不到"}
	b, err := json.Marshal(f) // Python：json.dumps(...)
	if err != nil {
		fmt.Println("Marshal 失敗：", err)
		return
	}
	fmt.Println(string(b)) // hash 是空字串被 omitempty 省略；secret 是小寫不會輸出

	var back File
	input := `{"id": 7, "path": "b.md", "size": 99, "unknown": "多出來的欄位會被忽略"}`
	if err := json.Unmarshal([]byte(input), &back); err != nil { // 要傳 pointer 才能把資料寫進去
		fmt.Println("Unmarshal 失敗：", err)
		return
	}
	fmt.Printf("%+v\n", back)

	s := newServer()

	// ===== 6. 真的開伺服器：go run ./lesson10 serve =====
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		fmt.Println("伺服器啟動：http://localhost:8080/files （Ctrl+C 結束）")
		// ListenAndServe 會一直跑，正常情況下不會 return
		log.Fatal(http.ListenAndServe(":8080", s.routes()))
	}

	// ===== 7. 示範模式：httptest 開一個臨時伺服器，打完就關 =====
	// 第 11 課寫測試時也會用到 httptest
	fmt.Println("== 7. 呼叫 API ==")
	ts := httptest.NewServer(s.routes())
	defer ts.Close()

	call(ts.URL, "GET", "/files", "")
	call(ts.URL, "GET", "/files?ext=.md", "")
	call(ts.URL, "GET", "/files/1", "")
	call(ts.URL, "GET", "/files/abc", "")
	call(ts.URL, "GET", "/files/99", "")
	call(ts.URL, "POST", "/files", `{"path":"new.md","size":10}`)
	call(ts.URL, "POST", "/files", `{"size":10}`)
	call(ts.URL, "DELETE", "/files", "") // 沒有註冊 DELETE → 405 Method Not Allowed
}
