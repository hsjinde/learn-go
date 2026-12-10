// 練習題 07：把「篩選檔案」拆成獨立的 package
//
// 這題要你自己建立新資料夾和新檔案：
//
//   exercise07\main.go                      ← 就是這個檔案（package main）
//   exercise07\internal\filter\filter.go    ← 你要新建的（package filter）
//
// 1. 在 filter.go 裡寫：
//      匯出（大寫）：
//        IsSupported(path string) bool
//            → 副檔名（不分大小寫）是 .pdf/.docx/.txt/.md，而且「不是」隱藏檔（檔名以 . 開頭）
//        Supported(paths []string) []string
//            → 回傳所有 IsSupported 的路徑（照原本順序）
//        CountByExt(paths []string) map[string]int
//            → 統計每種小寫副檔名有幾個
//      不匯出（小寫）的小工具：
//        ext(path string) string       → 回傳小寫副檔名
//        isHidden(path string) bool    → 檔名是否以 . 開頭
//      支援的副檔名清單也放在 filter.go，用小寫的 package 變數（外面不能改）
//      檔案第一行前面要寫 package 說明：// Package filter ...
// 2. 在 main.go import "gobasics/exercise07/internal/filter"，
//    用 filter.Supported、filter.CountByExt、filter.IsSupported 完成下面的輸出
//    （CountByExt 的結果要排序後再印）
// 3. 試試看在 main.go 呼叫 filter.ext("a.pdf")，看編譯錯誤訊息是什麼，看完再刪掉
//
// 預期輸出：
//    支援的檔案： [docs/規格書.PDF notes/待辦.md docs/報價單.pdf notes/readme.txt]
//    .md：1 個
//    .pdf：2 個
//    .txt：1 個
//    logo.png 支援嗎？ false
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise07
//    go doc ./exercise07/internal/filter
//    go vet ./...
//    gofmt -l .

package main

func main() {
	paths := []string{
		"docs/規格書.PDF",
		"docs/.~規格書.pdf", // Office 開檔時產生的暫存檔，要被排除
		"notes/待辦.md",
		"img/logo.png",
		"docs/報價單.pdf",
		"notes/readme.txt",
		"backup/old.zip",
	}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_ = paths

	// TODO: 先建立 internal\filter\filter.go，再回來這裡寫
	// 提示：用到 fmt、slices 時，記得加到 import
}
