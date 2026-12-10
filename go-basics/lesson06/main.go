// 第 6 課：interface
//
// 【為什麼這樣設計】
//   Python 是 duck typing：有 extract() 方法就能呼叫，但要「跑到那一行」才知道有沒有。
//   Go 的 interface 也是 duck typing，只是在「編譯時」就檢查：
//   interface 只列出「需要哪些 method」，任何型別只要有這些 method 就自動符合，
//   不需要寫 implements（Python 的 typing.Protocol 最接近這個概念）。
//   慣例：interface 要小（1～3 個 method），由「使用的一方」定義。
//
// 【在 nas-doc-search 哪裡會用到】
//   設計 Extractor 介面：PDF、Word、純文字各寫一個實作，
//   主流程只認 Extractor，之後要加新格式（例如 .pptx）完全不用改主流程。
//   另外 error 本身就是 interface，第 4 課用的 errors.New 回傳的就是它的實作。
//
// 執行：go run ./lesson06

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// ===== 1. 定義 interface：只寫 method 簽名 =====
// Python：
//
//	class Extractor(Protocol):
//	    def extract(self, path: str) -> str: ...
//	    def name(self) -> str: ...
type Extractor interface {
	Extract(path string) (string, error)
	Name() string
}

// ===== 2. 實作：只要有這兩個 method，就自動符合 Extractor =====
type PDFExtractor struct{}

func (PDFExtractor) Extract(path string) (string, error) {
	return "（假裝從 PDF 抽出的文字）" + path, nil
}
func (PDFExtractor) Name() string { return "pdf" }

type TextExtractor struct {
	MaxBytes int // 實作可以有自己的設定
}

func (t TextExtractor) Extract(path string) (string, error) {
	if t.MaxBytes <= 0 {
		return "", errors.New("MaxBytes 必須大於 0")
	}
	return "（假裝讀出的純文字）" + path, nil
}
func (TextExtractor) Name() string { return "text" }

// 編譯期檢查：確保型別真的符合介面，少寫 method 會在這裡就報錯
var _ Extractor = PDFExtractor{}
var _ Extractor = TextExtractor{}

// ===== 3. 用 interface 當參數：函式不在乎你給的是哪種實作 =====
func run(e Extractor, path string) {
	text, err := e.Extract(path)
	if err != nil {
		fmt.Printf("  [%s] 失敗：%v\n", e.Name(), err)
		return
	}
	fmt.Printf("  [%s] %s\n", e.Name(), text)
}

// ===== 4. 用 map 做「副檔名 → 實作」的註冊表 =====
// 加新格式只要多一行，主流程不用動
var registry = map[string]Extractor{
	".pdf": PDFExtractor{},
	".txt": TextExtractor{MaxBytes: 1 << 20},
	".md":  TextExtractor{MaxBytes: 1 << 20},
}

// ===== 5. fmt.Stringer：標準庫裡最常見的小 interface =====
// 只要有 String() string，fmt.Println 就會自動用它（像 Python 的 __str__）
type Chunk struct {
	Index int
	Text  string
}

func (c Chunk) String() string {
	return fmt.Sprintf("Chunk#%d(%d 字)", c.Index, len([]rune(c.Text)))
}

// ===== 6. 自訂 error 型別：error 就是「有 Error() string 的 interface」=====
type ExtractError struct {
	Path   string
	Reason string
}

func (e *ExtractError) Error() string {
	return e.Path + "：" + e.Reason
}

func extractByExt(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	e, ok := registry[ext]
	if !ok {
		return "", &ExtractError{Path: path, Reason: "沒有對應的 Extractor"}
	}
	return e.Extract(path)
}

func main() {
	fmt.Println("== 3. 同一個函式，不同實作 ==")
	run(PDFExtractor{}, "a.pdf")
	run(TextExtractor{MaxBytes: 1024}, "b.txt")
	run(TextExtractor{}, "c.txt") // MaxBytes 是零值 0 → 失敗

	fmt.Println("== 4. 註冊表分派 ==")
	for _, p := range []string{"規格書.PDF", "待辦.md", "logo.png"} {
		text, err := extractByExt(p)
		if err != nil {
			// errors.As：取出「特定型別」的錯誤，拿到裡面的欄位
			// Python：except ExtractError as e: print(e.path)
			var ee *ExtractError
			if errors.As(err, &ee) {
				fmt.Println("  ❌ 找不到解析器，路徑 =", ee.Path)
			}
			continue
		}
		fmt.Println("  ✅", text)
	}

	fmt.Println("== 5. Stringer ==")
	c := Chunk{Index: 3, Text: "地端文件搜尋"}
	fmt.Println(c) // 自動呼叫 c.String()

	fmt.Println("== 6. type assertion / type switch ==")
	// interface 變數裡面「實際裝的是什麼」，用 type assertion 取出來
	var e Extractor = TextExtractor{MaxBytes: 2048}
	if t, ok := e.(TextExtractor); ok { // comma-ok，失敗不會 panic
		fmt.Println("  是 TextExtractor，MaxBytes =", t.MaxBytes)
	}

	// any = interface{}，什麼都能裝（像 Python 沒寫型別）；能不用就不用
	values := []any{42, "hello", 3.14, c, nil}
	for _, v := range values {
		// Python：if isinstance(v, int): ... elif isinstance(v, str): ...
		switch x := v.(type) {
		case int:
			fmt.Println("  int，加一 =", x+1)
		case string:
			fmt.Println("  string，長度 =", len(x))
		case fmt.Stringer: // 也可以判斷「有沒有符合某個 interface」
			fmt.Println("  Stringer：", x.String())
		case nil:
			fmt.Println("  nil")
		default:
			fmt.Printf("  其他型別 %T\n", x)
		}
	}
}
