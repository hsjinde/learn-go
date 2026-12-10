// 第 11 課：testing
//
// 【為什麼這樣設計】
//   Python 要裝 pytest；Go 的測試工具內建在 go 指令裡：
//     - 測試檔以 _test.go 結尾，和被測的程式放在同一個資料夾
//     - 測試函式叫 TestXxx(t *testing.T)，用 go test 執行
//   Go 沒有 assert，刻意讓你用普通的 if 寫判斷，並自己寫清楚「得到什麼、預期什麼」，
//   失敗訊息一看就懂。最常見的寫法是 table-driven test（把測資列成表格）。
//
// 【在 nas-doc-search 哪裡會用到】
//   - Chunk、副檔名判斷這類純函式：table-driven test
//   - GET /files 這類 API：httptest 測 handler，不用真的開伺服器
//   - 搜尋品質的評估工具（給一組問題 → 檢查有沒有找到正確文件）也是用 go test 跑
//
// 本課的檔案：
//   lesson11\main.go        ← 程式進入點 + 一個 handler
//   lesson11\chunk.go       ← 被測試的函式（同一個 package main，可以拆成多個檔案）
//   lesson11\chunk_test.go  ← 測試
//
// 執行（在 go-basics 底下）：
//   go run ./lesson11                       ← 跑程式本身
//   go test ./lesson11                      ← 跑測試，只顯示結果
//   go test -v ./lesson11                   ← 顯示每個測試的名稱和結果
//   go test -run TestChunk -v ./lesson11    ← 只跑名稱符合 TestChunk 的測試
//   go test -cover ./lesson11               ← 顯示測試覆蓋率
//   go test -bench . ./lesson11             ← 跑 benchmark
//   go test ./...                           ← 跑整個 module 的所有測試

package main

import (
	"fmt"
	"net/http"
)

// healthHandler 被 chunk_test.go 的 TestHealthHandler 測試
func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func main() {
	chunks, err := Chunk("地端 AI 文件 搜尋 把 文件 切成 小塊", 3)
	if err != nil {
		fmt.Println("錯誤：", err)
		return
	}
	fmt.Println("chunks =", chunks)
	fmt.Println("a.PDF 支援嗎？", IsSupported("a.PDF"))
	fmt.Println("這課的重點在測試，請執行：go test -v ./lesson11")
}
