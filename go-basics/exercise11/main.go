// 練習題 11：幫現成的函式寫測試，並用測試抓出藏起來的 bug
//
// 下面的 HumanSize 和 NormalizePath 已經寫好了，但「其中一個藏了一個 bug」。
// 不要先盯著程式碼找 bug，請照規格寫測試，讓測試告訴你哪裡錯。
//
// 規格：
//   HumanSize(n int64) string
//     n < 1024           → "N B"        例：0 → "0 B"、1023 → "1023 B"
//     n < 1024*1024      → "x.x KB"     例：1024 → "1.0 KB"、1536 → "1.5 KB"
//     其他               → "x.x MB"     例：1048576 → "1.0 MB"、5242880 → "5.0 MB"
//   NormalizePath(p string) string
//     \ 換成 /、全部轉小寫、去掉開頭的 "./"
//     例：`Docs\規格書.PDF` → "docs/規格書.pdf"、"./Notes/A.md" → "notes/a.md"、"a.txt" → "a.txt"
//
// 1. 在 exercise11 資料夾新增 main_test.go（package main）
// 2. 用 table-driven test 寫 TestHumanSize：上面規格的 6 個例子都要列進去，每筆用 t.Run
// 3. 用 table-driven test 寫 TestNormalizePath：上面的 3 個例子 + 至少 1 個你自己想的
// 4. 執行 go test -v ./exercise11 → 應該會有測試失敗，從失敗訊息找出 bug
// 5. 修好 main.go 裡的 bug，再跑一次，全部 PASS
// 6. 加碼：執行 go test -cover ./exercise11 看覆蓋率。
//    為什麼不是 100%？哪幾行沒被測到？（提示：哪個函式你沒有測？它需要測嗎？）
//
// 失敗時的訊息格式建議：t.Errorf("HumanSize(%d) = %q，預期 %q", tt.n, got, tt.want)
//
// 寫完在 go-basics 底下執行：
//    go test -v ./exercise11
//    go vet ./...
//    gofmt -l .

package main

import (
	"fmt"
	"strings"
)

// HumanSize 把 bytes 轉成好讀的大小
func HumanSize(n int64) string {
	const kb = 1024
	const mb = 1024 * kb
	switch {
	case n <= kb:
		return fmt.Sprintf("%d B", n)
	case n < mb:
		return fmt.Sprintf("%.1f KB", float64(n)/kb)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/mb)
	}
}

// NormalizePath 統一路徑格式，當作資料庫的 key
func NormalizePath(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	p = strings.ToLower(p)
	return strings.TrimPrefix(p, "./")
}

func main() {
	fmt.Println(HumanSize(1536), NormalizePath(`Docs\規格書.PDF`))
	fmt.Println("這題的重點是測試，請執行：go test -v ./exercise11")
}
