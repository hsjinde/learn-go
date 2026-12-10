// 練習題 08：建立假資料夾 → 掃描 → 統計（專案階段 1 的掃描雛形）
//
// 1. 用 os.MkdirTemp 建立暫存資料夾 root，並 defer os.RemoveAll(root)
// 2. 把 samples 的每個檔案寫進 root：
//      samples 的 key 是用 / 分隔的相對路徑，要用 filepath.FromSlash 轉成作業系統的格式，
//      再用 filepath.Join(root, ...) 組出完整路徑
//      寫檔前要先 os.MkdirAll 建好它所在的資料夾（提示：filepath.Dir）
// 3. 用 filepath.WalkDir 掃描 root：
//      資料夾名稱是 ".git" 或 "node_modules" → 整個跳過（filepath.SkipDir）
//      只收集 .pdf/.docx/.txt/.md（不分大小寫），存成 File{Path, Size}
//      Path 要是「相對於 root、用 / 分隔」的路徑（提示：filepath.Rel、filepath.ToSlash）
//      .md 檔要另外數行數，加總起來（自己寫 countLines：os.Open + defer Close + bufio.Scanner）
// 4. 依 Path 排序後印出每個檔案，再印出總數、總大小、.md 總行數
//    每一個 err 都要處理（印出錯誤並 return），不可以用 _ 丟掉
//
// 預期輸出：
//    docs/2026/會議紀錄.md（31 bytes）
//    docs/規格書.txt（20 bytes）
//    notes/待辦.md（9 bytes）
//    共 3 個檔案，60 bytes
//    .md 總行數： 4
//
// 加碼：執行完確認暫存資料夾真的被刪掉了（提示：先把 root 印出來，再到檔案總管看）
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise08
//    go vet ./...
//    gofmt -l .

package main

// File 掃描結果
type File struct {
	Path string
	Size int64
}

func main() {
	// key：相對路徑（用 / 分隔）；value：檔案內容
	samples := map[string]string{
		"docs/規格書.txt":                   "第一章\n第二章\n",
		"docs/2026/會議紀錄.md":              "# 會議\n- 決議 A\n- 決議 B\n",
		"notes/待辦.md":                    "- 寫 Go\n",
		"notes/logo.png":                 "PNG",
		".git/config":                    "[core]\n",
		"web/node_modules/lib/readme.md": "不該被掃到\n",
	}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_ = samples

	// TODO: 從這裡開始寫
	// 提示：用到 bufio、fmt、io/fs、os、path/filepath、slices、strings 時，記得加到 import
}
