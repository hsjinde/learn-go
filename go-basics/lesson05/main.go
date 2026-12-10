// 第 5 課：struct、method、pointer
//
// 【為什麼這樣設計】
//   Go 沒有 class，也沒有繼承。資料用 struct 裝，行為用 method 掛在型別上，
//   要「重用」就用組合（把一個 struct 放進另一個），而不是繼承。
//   Python 的物件一律是「參考」，傳進函式改了就是改到本尊；
//   Go 的 struct 預設是「複製一份」傳進去，想改本尊要明確傳 pointer（*File）。
//   這讓你一看函式簽名就知道「它會不會改我的資料」。
//
// 【在 nas-doc-search 哪裡會用到】
//   掃描結果要存成 File{Path, Size, ModTime}，寫進 SQLite、轉成 JSON 回傳給 API；
//   像 Scanner 這種「有狀態、會被修改」的物件會用 pointer receiver。
//
// 執行：go run ./lesson05

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// ===== 1. 定義 struct：一組有名字的欄位 =====
// Python：
//
//	@dataclass
//	class File:
//	    path: str
//	    size: int
//	    mod_time: datetime
type File struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// ===== 2. value receiver：只讀資料、不修改時用 =====
// (f File) 寫在 func 和名字中間，叫 receiver，等於 Python 的 self
// Python：def ext(self) -> str:
func (f File) Ext() string {
	return strings.ToLower(filepath.Ext(f.Path))
}

func (f File) SizeMB() float64 {
	return float64(f.Size) / (1024 * 1024)
}

// ===== 3. pointer receiver：要「修改」自己時用 *File =====
// 如果這裡寫成 (f File)，改的只是複本，呼叫完原本的 File 不會變
func (f *File) Touch(t time.Time) {
	f.ModTime = t // Go 自動幫你解參考，不用寫 (*f).ModTime
}

// ===== 4. 建構函式慣例：NewXxx，回傳 pointer =====
// Go 沒有 __init__，用普通函式代替
type Scanner struct {
	Root  string
	Files []File
	seen  map[string]bool // 小寫開頭 = 外部 package 看不到（第 7 課會講）
}

func NewScanner(root string) *Scanner {
	return &Scanner{
		Root: root,
		seen: make(map[string]bool), // map 一定要初始化，不然寫入會 panic
	}
}

// Add 會修改 Scanner 的內容，所以用 pointer receiver
// 慣例：同一個型別只要有一個 method 需要 pointer receiver，其他 method 也一律用 pointer
// （Scanner 就是全用 pointer；上面的 File 故意混用，只是為了對照兩者的差別）
func (s *Scanner) Add(f File) bool {
	if s.seen[f.Path] {
		return false // 重複的路徑不加
	}
	s.seen[f.Path] = true
	s.Files = append(s.Files, f)
	return true
}

func (s *Scanner) TotalSize() int64 {
	var total int64
	for _, f := range s.Files {
		total += f.Size
	}
	return total
}

// ===== 5. 組合（embedding）：把 File 嵌進去，直接「繼承」它的欄位和 method =====
// 不是繼承，是「有一個」File，只是存取時可以省略中間的名字
type IndexedFile struct {
	File       // 沒寫欄位名稱 = 嵌入
	ChunkCount int
}

// 普通函式收 value：拿到的是複本
func renameCopy(f File) {
	f.Path = "改掉了.pdf"
}

// 普通函式收 pointer：改到本尊
func renamePtr(f *File) {
	f.Path = "改掉了.pdf"
}

func main() {
	fmt.Println("== 1. 建立 struct ==")
	// 用欄位名稱初始化（推薦）；沒寫到的欄位是零值
	f := File{Path: "docs/規格書.PDF", Size: 3_145_728}
	fmt.Println(f.Path, f.Size, f.ModTime.IsZero()) // time.Time 的零值是 0001-01-01
	fmt.Printf("%+v\n", f)                          // %+v 會印出欄位名稱，debug 很好用

	fmt.Println("== 2. value receiver ==")
	fmt.Printf("%s → %s，%.2f MB\n", f.Path, f.Ext(), f.SizeMB())

	fmt.Println("== 3. pointer receiver ==")
	t := time.Date(2026, 12, 10, 9, 0, 0, 0, time.Local)
	f.Touch(t) // f 是變數（可以取位址），Go 會自動幫你變成 (&f).Touch(t)
	fmt.Println("ModTime =", f.ModTime.Format("2006-01-02 15:04"))
	// ⚠️ Go 的時間格式不是 %Y-%m-%d，而是用「2006-01-02 15:04:05」這個固定的參考時間

	fmt.Println("== 4. 值 vs 指標 ==")
	g := f // struct 賦值 = 複製整份（Python 是共用同一個物件！）
	g.Size = 0
	fmt.Println("f.Size =", f.Size, "g.Size =", g.Size)

	renameCopy(f)
	fmt.Println("renameCopy 之後：", f.Path) // 沒變
	renamePtr(&f)                         // & 取位址
	fmt.Println("renamePtr 之後：", f.Path)  // 變了

	p := &f             // p 的型別是 *File
	p.Size = 999        // 透過 pointer 改欄位，一樣用 .
	fmt.Println(f.Size) // 999

	var nothing *File           // pointer 的零值是 nil（像 Python 的 None）
	fmt.Println(nothing == nil) // true
	// fmt.Println(nothing.Path)    // ← nil pointer 存取欄位會 panic

	fmt.Println("== 5. 建構函式 + 有狀態的物件 ==")
	s := NewScanner("D:/NAS")
	s.Add(File{Path: "a.pdf", Size: 100})
	s.Add(File{Path: "b.md", Size: 50})
	added := s.Add(File{Path: "a.pdf", Size: 100}) // 重複
	fmt.Println("重複的有加進去嗎？", added)
	fmt.Println("檔案數：", len(s.Files), "總大小：", s.TotalSize())

	fmt.Println("== 6. 組合 ==")
	idx := IndexedFile{
		File:       File{Path: "c.docx", Size: 2048},
		ChunkCount: 12,
	}
	// 可以直接用 File 的欄位和 method，不用寫 idx.File.Path
	fmt.Println(idx.Path, idx.Ext(), idx.ChunkCount)

	// ===== 7. struct 可以用 == 比較（所有欄位都能比較時）=====
	a := File{Path: "x.txt", Size: 1}
	b := File{Path: "x.txt", Size: 1}
	fmt.Println("a == b ?", a == b) // true，比的是內容
}
