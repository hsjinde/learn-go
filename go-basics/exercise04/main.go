// 練習題 04：用函式 + error 改寫「檔案檢查」
//
// 1. 用 errors.New 定義三個 sentinel error：
//      ErrHidden   → "隱藏檔"
//      ErrEmpty    → "檔案是空的"
//      ErrTooLarge → "檔案太大"
// 2. 寫 func checkFile(path string, size int64) error，依序檢查：
//      檔名（不含資料夾）以 "." 開頭 → ErrHidden   （提示：filepath.Base、strings.HasPrefix）
//      size == 0                       → ErrEmpty
//      size > 10 MB                    → ErrTooLarge（10 MB 用 const 定義）
//      都沒問題                         → nil
//    回傳錯誤時要用 fmt.Errorf + %w 把路徑包進去，例如「docs/.DS_Store：隱藏檔」
// 3. 在 main 裡用 for 跑過 files：
//      通過的印「✅ 路徑」；失敗的印「❌ 錯誤訊息」
//      用 errors.Is 分別統計三種錯誤各幾個，最後印出統計
// 4. 寫 func splitChunks(words []string, size int) ([][]string, error)：
//      把 words 每 size 個切成一組（第 3 課的 chunk 迴圈）
//      size <= 0 時回傳 nil 和錯誤「chunk 大小必須大於 0，收到 0」（數字要用 %d 帶入）
//    在 main 裡分別用 size = 3 和 size = 0 呼叫，成功印出結果、失敗印「錯誤： ...」
//
// 預期輸出：
//    ✅ docs/規格書.pdf
//    ❌ docs/.DS_Store：隱藏檔
//    ❌ notes/空白.md：檔案是空的
//    ❌ video/錄影.mp4：檔案太大
//    ✅ notes/待辦.md
//    通過 2 個；隱藏檔 1、空檔 1、太大 1
//    [[地端 AI 文件] [搜尋 切成 小塊] [測試]]
//    錯誤： chunk 大小必須大於 0，收到 0
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise04
//    go vet ./...
//    gofmt -l .

package main

func main() {
	files := []struct {
		path string
		size int64
	}{
		{"docs/規格書.pdf", 2_000_000},
		{"docs/.DS_Store", 4096},
		{"notes/空白.md", 0},
		{"video/錄影.mp4", 300 * 1024 * 1024},
		{"notes/待辦.md", 1200},
	}
	words := []string{"地端", "AI", "文件", "搜尋", "切成", "小塊", "測試"}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_, _ = files, words

	// TODO: 從這裡開始寫（checkFile、splitChunks 寫在 main 外面）
	// 提示：用到 errors、fmt、path/filepath、strings 時，記得加到 import
}
