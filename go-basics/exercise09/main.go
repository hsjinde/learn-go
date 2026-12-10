// 練習題 09：用 worker pool 同時算 hash，限制最多 3 個同時跑
//
// fakeHash 已經寫好了：它會假裝花 30ms 算 hash，並自動記錄「同時有幾個在跑」的最高紀錄（peak）。
// 你不用改 fakeHash，只要寫 main。
//
// 1. 定義 struct Result{Path, Hash string}
// 2. 建立 jobs（chan string）和 results（chan Result）兩個 channel
// 3. 用 const numWorkers = 3 開 3 個 worker（sync.WaitGroup + wg.Go）：
//      每個 worker 用 for range jobs 不斷拿路徑 → 呼叫 fakeHash → 把 Result 送進 results
// 4. 另開一個 goroutine 把 paths 全部送進 jobs，送完 close(jobs)
// 5. 另開一個 goroutine 等所有 worker 結束（wg.Wait）後 close(results)
// 6. main 用 for range results 把結果收進 map[string]string（路徑 → hash）
// 7. 把 map 的 key 排序後印出「路徑 → hash」，最後印出總數和 peak
//
// 驗收：
//    - peak 一定要是 3（如果是 10，代表你沒有限制數量；如果是 1，代表沒有同時跑）
//    - 把 numWorkers 改成 5，peak 應該變成 5，而且整體跑得更快
//    - 忘了 close(jobs) 或 close(results) 會發生什麼事？試試看，記下錯誤訊息
//
// 預期輸出：
//    docs/a.pdf → 13556
//    docs/b.pdf → 13556
//    docs/c.docx → 15445
//    docs/會議紀錄.docx → 2a88a
//    docs/規格書.pdf → 22cce
//    notes/d.md → 13556
//    notes/e.md → 13556
//    notes/f.txt → 15445
//    notes/待辦.md → 1d001
//    readme.txt → 13556
//    處理 10 個檔案，同時最多 3 個
//
// 寫完在 go-basics 底下執行：
//    go run ./exercise09
//    go vet ./...
//    gofmt -l .

package main

import (
	"fmt"
	"sync"
	"time"
)

// ===== 以下是題目提供的工具，不用改 =====

var (
	statMu  sync.Mutex
	running int // 現在有幾個 fakeHash 正在跑
	peak    int // 同時在跑的最高紀錄
)

// fakeHash 假裝花 30ms 算出 path 的 hash
func fakeHash(path string) string {
	statMu.Lock()
	running++
	peak = max(peak, running)
	statMu.Unlock()

	time.Sleep(30 * time.Millisecond)

	statMu.Lock()
	running--
	statMu.Unlock()
	return fmt.Sprintf("%x", len(path)*7919)
}

// ===== 以上是題目提供的工具 =====

func main() {
	paths := []string{
		"docs/a.pdf", "docs/b.pdf", "docs/c.docx", "notes/d.md", "notes/e.md",
		"notes/f.txt", "docs/規格書.pdf", "docs/會議紀錄.docx", "notes/待辦.md", "readme.txt",
	}

	// 這行只是讓骨架能編譯（宣告了沒用到會報錯）；開始寫之後就刪掉
	_ = paths

	// TODO: 從這裡開始寫
	// 提示：會用到 slices，記得加到 import
}
