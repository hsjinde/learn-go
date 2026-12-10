// 第 9 課：goroutine、channel、sync.WaitGroup
//
// 【為什麼這樣設計】
//   Python 有 GIL，CPU 工作要開 multiprocessing；asyncio 又得整條呼叫鏈都寫 async。
//   Go 只要在函式呼叫前加 go，就開一個 goroutine（非常輕量，開上萬個也沒問題），
//   一般函式不用改寫，也能真的同時跑在多顆 CPU 上。
//   goroutine 之間的溝通用 channel（像 Python 的 queue.Queue，但內建在語言裡）：
//   「不要用共享記憶體來溝通，要用溝通來共享記憶體」。
//   要等一群 goroutine 都做完，用 sync.WaitGroup（像 concurrent.futures.wait）。
//
// 【在 nas-doc-search 哪裡會用到】
//   掃描到上千個檔案後，要「同時」抽文字、算 embedding，
//   但不能一次開一千個（會把 NAS 的 CPU / 記憶體 / API 額度打爆），
//   所以用「固定數量的 worker + 任務 channel」限制同時處理的數量 —— 就是本課第 4 段。
//
// 執行：go run ./lesson09
// ⚠️ 同時執行的東西「順序不固定」，每次跑的輸出順序都可能不同，這是正常的。

package main

import (
	"cmp"
	"fmt"
	"slices"
	"sync"
	"time"
)

// 假裝處理一個檔案：花一點時間，回傳字數
func extract(path string) int {
	time.Sleep(time.Duration(len(path)) * time.Millisecond)
	return len([]rune(path)) * 100
}

type Result struct {
	Path  string
	Words int
}

func main() {
	files := []string{"a.pdf", "規格書.docx", "notes/待辦.md", "b.txt", "c.pdf", "會議紀錄.docx"}

	// ===== 1. goroutine + WaitGroup =====
	// Python：
	//   with ThreadPoolExecutor() as ex: ex.map(extract, files)
	fmt.Println("== 1. goroutine + WaitGroup ==")
	var wg sync.WaitGroup
	for _, f := range files {
		// wg.Go（Go 1.25+）= 開一個 goroutine，並自動幫你 Add(1) / Done()
		// 網路上、舊程式碼常見的寫法是這樣，效果一樣：
		//   wg.Add(1)
		//   go func() {
		//       defer wg.Done()
		//       ...
		//   }()
		wg.Go(func() {
			fmt.Println("  處理完", f) // Go 1.22 起每一圈的 f 都是新變數，可以放心在 goroutine 裡用
		})
	}
	wg.Wait() // 等全部做完；少了這行，main 結束時 goroutine 會被直接砍掉

	// ===== 2. channel：在 goroutine 之間傳資料 =====
	fmt.Println("== 2. channel ==")
	ch := make(chan string) // 沒有緩衝：送的人會卡住，直到有人收
	go func() {
		for _, f := range files[:3] {
			ch <- f // 送進 channel
		}
		close(ch) // 送完要 close，收的那邊的 range 才會結束
	}()
	for f := range ch { // 一直收，直到 channel 被 close
		fmt.Println("  收到", f)
	}

	// 有緩衝的 channel：可以先放 N 個，不用等人收
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2
	fmt.Println("  緩衝 channel 長度：", len(buf), "容量：", cap(buf))

	// ===== 3. Mutex：真的要共享資料時，用鎖保護 =====
	// 很多 goroutine 同時寫同一個 map 會 crash（fatal error: concurrent map writes）
	fmt.Println("== 3. Mutex ==")
	var mu sync.Mutex
	counts := make(map[string]int)
	var wg2 sync.WaitGroup
	for _, f := range files {
		wg2.Go(func() {
			words := extract(f)
			mu.Lock() // Python：with lock:
			counts[f] = words
			mu.Unlock()
		})
	}
	wg2.Wait()
	fmt.Println("  處理了", len(counts), "個檔案")

	// ===== 4. worker pool：限制「同時最多 N 個」在處理 =====
	fmt.Println("== 4. worker pool ==")
	const numWorkers = 3
	jobs := make(chan string)    // 任務佇列
	results := make(chan Result) // 結果

	var workers sync.WaitGroup
	for id := range numWorkers { // 開 3 個 worker
		workers.Go(func() {
			for path := range jobs { // 每個 worker 不斷從 jobs 拿任務，直到 jobs 被 close
				results <- Result{Path: path, Words: extract(path)}
			}
			fmt.Printf("  worker %d 下班\n", id)
		})
	}

	// 派工：另開一個 goroutine 把任務丟進去，丟完 close
	go func() {
		for _, f := range files {
			jobs <- f
		}
		close(jobs)
	}()

	// 所有 worker 做完之後，關掉 results，下面的 range 才會結束
	go func() {
		workers.Wait()
		close(results)
	}()

	// 主 goroutine 負責收結果
	var all []Result
	for r := range results {
		all = append(all, r)
	}
	// 完成順序是隨機的；要固定輸出就排序
	slices.SortFunc(all, func(a, b Result) int { return cmp.Compare(a.Path, b.Path) })
	for _, r := range all {
		fmt.Printf("  %s：%d 字\n", r.Path, r.Words)
	}

	// ===== 5. select：同時等好幾個 channel，常用來做 timeout =====
	fmt.Println("== 5. select + timeout ==")
	slow := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slow <- "慢慢的結果"
	}()
	select {
	case r := <-slow:
		fmt.Println("  拿到：", r)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("  等太久，放棄（timeout）")
	}
}
