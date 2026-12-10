// 第 4 課：函式、多回傳值、error 處理
//
// 【為什麼這樣設計】
//   Python 用 try/except 處理錯誤：錯誤會「往上飛」，沒接住就整支程式掛掉，
//   而且光看函式簽名看不出它會不會丟例外。
//   Go 把錯誤當成「普通的回傳值」：會失敗的函式最後一個回傳值是 error，
//   呼叫端「一定看得到」，也被逼著當場決定要處理還是往上回傳。
//   寫起來比較囉嗦（一堆 if err != nil），但錯誤路徑一目瞭然。
//
// 【在 nas-doc-search 哪裡會用到】
//   讀檔、解析 PDF、寫 SQLite、呼叫 embedding API 全部都可能失敗，
//   專案規範「錯誤一律處理」：每個 err 都要 return 出去或記 log，不能丟掉。
//
// 執行：go run ./lesson04

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ===== 1. 基本函式：參數型別寫在名字後面，回傳型別寫在最後 =====
// Python：def human_size(n: int) -> str:
func humanSize(n int64) string {
	const mb = 1024 * 1024
	return fmt.Sprintf("%.2f MB", float64(n)/mb)
}

// ===== 2. 多回傳值：Python 回傳 tuple，Go 直接支援 =====
// Python：def split_name(p): return stem, ext
func splitName(path string) (string, string) {
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(filepath.Base(path), ext)
	return stem, strings.ToLower(ext)
}

// ===== 3. sentinel error：事先定義好、可以拿來比對的錯誤 =====
// 慣例：變數名稱以 Err 開頭；英文訊息要小寫開頭、結尾不加標點
var (
	ErrEmpty       = errors.New("檔案是空的")
	ErrTooLarge    = errors.New("檔案太大")
	ErrUnsupported = errors.New("不支援的格式")
)

// ===== 4. 會失敗的函式：最後一個回傳值是 error =====
// 成功 → 回傳結果 + nil；失敗 → 回傳零值 + 錯誤
// Python 會寫 raise ValueError(...)；Go 是 return "", err
func pickExtractor(path string, size int64) (string, error) {
	const maxSize = 50 * 1024 * 1024
	if size == 0 {
		return "", ErrEmpty
	}
	if size > maxSize {
		// fmt.Errorf + %w：加上前後文，同時「包住」原本的錯誤，之後還能用 errors.Is 認出來
		// Python：raise TooLarge(...) from e
		return "", fmt.Errorf("%s（%s）：%w", path, humanSize(size), ErrTooLarge)
	}

	_, ext := splitName(path)
	switch ext {
	case ".pdf":
		return "PDF 解析器", nil
	case ".docx":
		return "Word 解析器", nil
	case ".txt", ".md":
		return "純文字解析器", nil
	}
	return "", fmt.Errorf("%s：%w", path, ErrUnsupported)
}

// ===== 5. 錯誤往上傳：自己處理不了，就加上前後文回傳給呼叫者 =====
func processFile(path string, size int64) error {
	extractor, err := pickExtractor(path, size)
	if err != nil {
		return fmt.Errorf("處理失敗：%w", err) // 一層一層包起來，訊息會越來越完整
	}
	fmt.Printf("  %s → 使用 %s\n", path, extractor)
	return nil
}

// ===== 6. 可變參數：Python 的 *args =====
func sumSizes(sizes ...int64) int64 {
	var total int64
	for _, s := range sizes { // sizes 在函式裡就是一個 []int64
		total += s
	}
	return total
}

// ===== 7. named return + defer：函式結束前一定會執行 =====
// defer 像 Python 的 try/finally，常用來關檔案、解鎖
func countdown() (result string) {
	defer fmt.Println("  （defer：函式要結束了）")
	result = "倒數完成"
	return // named return 可以直接 return，但只建議用在很短的函式
}

func main() {
	fmt.Println("== 1~2. 基本函式、多回傳值 ==")
	fmt.Println(humanSize(2_048_000))
	stem, ext := splitName("docs/規格書.PDF")
	fmt.Println("stem =", stem, "ext =", ext)
	_, onlyExt := splitName("notes/待辦.md") // 不需要的回傳值用 _ 丟掉
	fmt.Println("只要副檔名：", onlyExt)

	fmt.Println("== 3~5. error 處理 ==")
	// 匿名 struct 的 slice：把「路徑 + 大小」綁在一起（struct 第 5 課會細講）
	files := []struct {
		path string
		size int64
	}{
		{"docs/規格書.pdf", 1_000_000},
		{"docs/空白.docx", 0},
		{"video/demo.pdf", 80 * 1024 * 1024},
		{"img/logo.png", 5_000},
	}
	for _, f := range files {
		// 最常見的寫法：呼叫 → 立刻檢查 err
		if err := processFile(f.path, f.size); err != nil {
			fmt.Println("  ❌", err)

			// errors.Is：就算被 %w 包了好幾層，也能認出是哪一種錯誤
			// Python：except TooLarge:
			switch {
			case errors.Is(err, ErrEmpty):
				fmt.Println("     → 空檔案，直接略過")
			case errors.Is(err, ErrTooLarge):
				fmt.Println("     → 太大，記到 log 等人工處理")
			case errors.Is(err, ErrUnsupported):
				fmt.Println("     → 格式不支援，略過")
			}
		}
	}

	fmt.Println("== 6. 可變參數 ==")
	fmt.Println(sumSizes(100, 200, 300))
	sizes := []int64{1, 2, 3}
	fmt.Println(sumSizes(sizes...)) // 把 slice 展開傳進去，像 Python 的 f(*sizes)

	fmt.Println("== 7. defer ==")
	fmt.Println(countdown())

	// ===== 8. 函式也是值：可以存進變數、當參數傳 =====
	// Python：is_doc = lambda path: ...
	isDoc := func(path string) bool {
		_, ext := splitName(path)
		return ext == ".pdf" || ext == ".docx"
	}
	fmt.Println("== 8. 函式當值 ==")
	fmt.Println(isDoc("a.PDF"), isDoc("b.png"))
}
