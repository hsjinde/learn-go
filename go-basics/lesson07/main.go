// 第 7 課：package、大小寫匯出、專案結構
//
// 【為什麼這樣設計】
//   Python 用 _底線 表示「私有」，但只是君子協定，外面還是讀得到。
//   Go 用「第一個字母大小寫」決定能不能被別的 package 使用，而且由編譯器強制：
//     大寫開頭（File、New、ErrNotFound）→ 匯出，別的 package 可以用
//     小寫開頭（hash、normalize）       → 只有同一個 package 看得到
//   一個資料夾 = 一個 package；import 路徑 = 「module 名稱 / 資料夾路徑」。
//   放在 internal/ 底下的 package，只有 internal 的「上一層」以內的程式能 import，
//   別的專案想用也用不了 → 可以放心改，不怕弄壞別人。
//
// 【在 nas-doc-search 哪裡會用到】
//   專案會拆成：
//     cmd/server/main.go        ← 程式進入點，只負責組裝
//     internal/store/           ← SQLite 存取
//     internal/watcher/         ← fsnotify 監控
//     internal/extractor/       ← 各種格式的解析器
//   這一課的 lesson07 就是同樣的縮小版。
//
// 本課的檔案結構：
//   lesson07\main.go                     package main
//   lesson07\internal\store\store.go     package store
//   lesson07\internal\textutil\textutil.go  package textutil
//
// 執行：go run ./lesson07
// 看 package 說明：go doc ./lesson07/internal/store

package main

import (
	"errors"
	"fmt"

	// 標準庫和自己的 package 之間空一行（goimports 的慣例）
	// 路徑 = go.mod 的 module 名稱（gobasics）+ 資料夾路徑
	// Python：from lesson07.internal import store
	"gobasics/lesson07/internal/store"
	"gobasics/lesson07/internal/textutil"
)

func main() {
	fmt.Println("== 1. 使用別的 package：package名稱.匯出名稱 ==")
	s := store.New()
	s.Add(`docs\規格書.pdf`, 2048) // 反引號是 raw string，\ 不會被當跳脫字元（像 Python 的 r"..."）
	s.Add("notes/待辦.md", 120)
	s.Add("docs/會議紀錄.docx", 4096)

	for _, f := range s.List() {
		// f.Path、f.Size 是大寫 → 可以讀
		// f.hash 是小寫 → 這裡寫 f.hash 會編譯失敗：f.hash undefined (cannot refer to unexported field hash)
		fmt.Printf("  %s（%d bytes，hash=%s）\n", f.Path, f.Size, f.Hash())
	}

	fmt.Println("== 2. 匯出的錯誤可以跨 package 比對 ==")
	if _, err := s.Get("nope.pdf"); errors.Is(err, store.ErrNotFound) {
		fmt.Println("  nope.pdf：", err)
	}
	f, err := s.Get("DOCS/規格書.PDF") // store 內部會 normalize，大小寫、斜線不影響
	if err != nil {
		fmt.Println("  意外錯誤：", err)
		return
	}
	fmt.Println("  找到：", f.Path)

	fmt.Println("== 3. 匯出的常數和函式 ==")
	for i, c := range textutil.Chunk("地端 AI 文件 搜尋 把 文件 切成 小塊", textutil.DefaultChunkSize) {
		fmt.Println("  chunk", i, c)
	}

	// 下面這些都會編譯失敗（可以拿掉註解試試看錯誤訊息）：
	// store.normalize("x")         // 未匯出的函式
	// _ = store.Store{}.files       // 未匯出的欄位
}
