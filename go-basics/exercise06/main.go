// 練習題 06：設計 Extractor 介面，用註冊表分派
//
// 1. 定義 interface Extractor：
//      Extract(raw string) (string, error)   ← raw 是檔案內容，回傳抽出來的純文字
//      Name() string
// 2. 寫兩個實作：
//      PlainExtractor    → Name() 回傳 "plain"；Extract 回傳去掉前後空白的 raw（strings.TrimSpace）
//      MarkdownExtractor → Name() 回傳 "markdown"；Extract 逐行處理：
//                            去掉前後空白 → 去掉開頭的 "#" 和空白 → 去掉開頭的 "- "
//                            空行不要；剩下的行用一個空白接起來
//                            如果一行都不剩 → 回傳錯誤「沒有內容」
//      （提示：strings.Split(raw, "\n")、strings.TrimLeft(line, "# ")、strings.TrimPrefix、strings.Join）
//    再加一行 var _ Extractor = PlainExtractor{}（MarkdownExtractor 也一樣）做編譯期檢查
// 3. 用 map[string]Extractor 建註冊表：".txt" → PlainExtractor、".md" → MarkdownExtractor
// 4. 自訂錯誤型別 UnsupportedError{Ext string}，Error() 回傳「不支援的副檔名 .png」這樣的訊息
// 5. 寫 func extract(path, raw string) (string, error)：
//      副檔名轉小寫 → 查註冊表 → 查不到回傳 &UnsupportedError{...}
//      Extract 失敗時，用 %w 包成「[markdown] notes/空白.md：沒有內容」
// 6. 定義 struct Summary{OK, Failed int}，實作 String() 回傳「成功 2、失敗 3」（fmt.Stringer）
// 7. main：把 docs 的 key 排序後逐一處理
//      成功印「路徑 → "文字"」（用 %q）
//      UnsupportedError 用 errors.As 取出來，印「略過 路徑（副檔名）」
//      其他錯誤印「失敗： 錯誤訊息」
//      最後 fmt.Println(summary)
//
// 預期輸出：
//    略過 data/表格.xlsx（.xlsx）
//    略過 img/logo.png（.png）
//    notes/待辦.md → "待辦 寫 Go 做專案"
//    失敗： [markdown] notes/空白.md：沒有內容
//    readme.TXT → "地端 AI 文件搜尋"
//    成功 2、失敗 3
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise06
//    go vet ./...
//    gofmt -l .

package main

func main() {
	// key：檔案路徑；value：檔案內容
	docs := map[string]string{
		"notes/待辦.md":  "# 待辦\n- 寫 Go\n- 做專案\n",
		"readme.TXT":   "  地端 AI 文件搜尋  \n",
		"notes/空白.md":  "#\n\n",
		"img/logo.png": "\x89PNG",
		"data/表格.xlsx": "PK...",
	}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_ = docs

	// TODO: 從這裡開始寫（interface、struct、method、extract 寫在 main 外面）
	// 提示：用到 errors、fmt、path/filepath、slices、strings 時，記得加到 import
}
