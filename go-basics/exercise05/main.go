// 練習題 05：用 struct + method 管理文件
//
// 1. 定義 struct Document，欄位：Path string、Size int64、Tags []string
// 2. 幫 Document 加 method：
//      Ext() string        → 回傳小寫副檔名（只讀 → value receiver）
//      AddTag(tag string)  → 加一個標籤，重複的不加（會修改 → pointer receiver）
// 3. 定義 struct Library，裡面用一個 []Document 存文件（欄位小寫）
//      NewLibrary() *Library
//      (l *Library) Add(d Document) error
//          → 已經有相同 Path 時，回傳包了 ErrDuplicate 的錯誤，例如「docs/規格書.PDF：路徑重複」
//      (l *Library) TotalSize() int64       → 所有文件大小加總
//      (l *Library) ByExt(ext string) []Document → 回傳指定副檔名的文件（照加入順序）
// 4. 在 main 裡：
//      a. 建立 doc := Document{Path: "docs/規格書.PDF", Size: 2048}
//         依序 AddTag("規格")、AddTag("2026")、AddTag("規格")，印出路徑、副檔名、標籤
//      b. 建立 Library，依序 Add 下面 4 份文件（第 1 份就是 doc），失敗印「加入失敗： ...」
//      c. 印出總大小，再用 ByExt(".pdf") 印出所有 PDF
//
// 註：Document 故意混用 value / pointer receiver 來對照差別；實務上會統一用 pointer（見 lesson05）
//
// 思考題（寫在回覆裡就好）：如果 AddTag 用 value receiver (d Document)，會發生什麼事？為什麼？
//
// 預期輸出：
//    docs/規格書.PDF 副檔名 .pdf，標籤 [規格 2026]
//    加入失敗： docs/規格書.PDF：路徑重複
//    總大小： 6264
//    PDF： docs/規格書.PDF
//    PDF： docs/報價單.pdf
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise05
//    go vet ./...
//    gofmt -l .

package main

import "errors"

// ErrDuplicate 已經幫你定義好了
var ErrDuplicate = errors.New("路徑重複")

// TODO: 在這裡定義 Document、Library 和它們的 method

func main() {
	// TODO: 從這裡開始寫
	// 要加入 Library 的 4 份文件：
	//   doc（上面第 4-a 步建立的）
	//   {Path: "notes/待辦.md", Size: 120}
	//   {Path: "docs/報價單.pdf", Size: 4096}
	//   {Path: "docs/規格書.PDF", Size: 1}   ← 路徑重複，應該加入失敗
	// 提示：用到 fmt、path/filepath、strings 時，記得加到 import
}
