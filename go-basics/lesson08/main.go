// 第 8 課：檔案操作、filepath.Join、filepath.WalkDir
//
// 【為什麼這樣設計】
//   Python 用 open() + with 自動關檔；Go 沒有 with，改用「打開後馬上 defer Close()」。
//   路徑一律用 filepath.Join 組，不要自己拼 "/" 或 "\\"：
//   它會依作業系統用正確的分隔符號（Windows 開發、Linux 部署都不用改程式）。
//   走訪資料夾用 filepath.WalkDir（像 Python 的 os.walk），
//   每遇到一個檔案或資料夾就呼叫一次你給的函式，錯誤也交給你決定要不要繼續。
//
// 【在 nas-doc-search 哪裡會用到】
//   專案階段 1：掃描 NAS 資料夾 → 拿到每個檔案的路徑、大小、修改時間 → 存進 SQLite。
//   這一課的 scan 函式幾乎就是那個功能的雛形。
//
// 本課會在暫存資料夾建立假檔案，執行完自動刪除，不會動到你的電腦。
// 執行：go run ./lesson08

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// File 和第 5 課一樣，掃描結果用 struct 裝
type File struct {
	Path    string // 相對於掃描根目錄的路徑
	Size    int64
	ModTime time.Time
}

// ===== 4. WalkDir：走訪整個資料夾樹 =====
// Python：
//
//	for dirpath, dirnames, filenames in os.walk(root): ...
func scan(root string) ([]File, error) {
	var files []File
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // 讀不到這個路徑（例如沒權限）→ 整個 WalkDir 停下來並回傳錯誤
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir // 跳過隱藏資料夾（例如 .git），裡面的東西都不看
			}
			return nil // 資料夾本身不收集，繼續往下走
		}

		info, err := d.Info() // 要大小、修改時間時才呼叫（WalkDir 比舊的 Walk 快就是因為這個延遲讀取）
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path) // 轉成相對路徑，像 Python 的 os.path.relpath
		if err != nil {
			return err
		}
		files = append(files, File{
			Path:    filepath.ToSlash(rel), // 統一用 / 顯示，Windows 和 Linux 輸出一樣
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("掃描 %s：%w", root, err)
	}
	return files, nil
}

// ===== 5. 逐行讀檔：打開 → defer 關閉 → bufio.Scanner =====
// Python：
//
//	with open(path, encoding="utf-8") as f:
//	    for line in f: ...
func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close() // 不管下面從哪裡 return，結束前都會關檔（像 with 的效果）

	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	return n, sc.Err() // 讀到一半出錯也要回報
}

func main() {
	// ===== 1. 建立暫存資料夾（像 Python 的 tempfile.mkdtemp）=====
	root, err := os.MkdirTemp("", "lesson08-*")
	if err != nil {
		fmt.Println("建立暫存資料夾失敗：", err)
		return
	}
	defer os.RemoveAll(root) // main 結束時清掉整個資料夾
	fmt.Println("暫存資料夾建立完成（結束後會自動刪除）")

	// ===== 2. filepath.Join 組路徑 + MkdirAll 建資料夾 =====
	// Python：os.path.join(root, "docs", "2026")、os.makedirs(..., exist_ok=True)
	docsDir := filepath.Join(root, "docs", "2026")
	if err := os.MkdirAll(docsDir, 0o755); err != nil { // 0o755 是 Linux 權限，Windows 會忽略
		fmt.Println("建立資料夾失敗：", err)
		return
	}
	for _, dir := range []string{"notes", ".git"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			fmt.Println("建立資料夾失敗：", err)
			return
		}
	}

	// ===== 3. 一次寫入 / 一次讀出整個檔案 =====
	// Python：Path(p).write_text(s)、Path(p).read_text()
	samples := map[string]string{
		filepath.Join(docsDir, "規格書.txt"):     "第一行\n第二行\n第三行\n",
		filepath.Join(root, "notes", "待辦.md"): "# 待辦\n- 寫 Go\n",
		filepath.Join(root, ".git", "config"): "不該被掃到\n",
	}
	for path, content := range samples {
		// os.WriteFile 吃的是 []byte，字串要轉型
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			fmt.Println("寫檔失敗：", err)
			return
		}
	}

	data, err := os.ReadFile(filepath.Join(root, "notes", "待辦.md"))
	if err != nil {
		fmt.Println("讀檔失敗：", err)
		return
	}
	fmt.Printf("讀到 %d bytes：%q\n", len(data), string(data))

	// 讀不存在的檔案：用 errors.Is 判斷是不是「不存在」
	// Python：except FileNotFoundError:
	if _, err := os.ReadFile(filepath.Join(root, "nope.txt")); errors.Is(err, fs.ErrNotExist) {
		fmt.Println("nope.txt 不存在（這是預期中的錯誤）")
	}

	// ===== 4. 掃描 =====
	files, err := scan(root)
	if err != nil {
		fmt.Println(err)
		return
	}
	// WalkDir 會依字母順序走，但排序一次比較保險、輸出也固定
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	fmt.Println("掃描結果（.git 被跳過）：")
	for _, f := range files {
		fmt.Printf("  %s  %d bytes  修改於今天？%v\n",
			f.Path, f.Size, f.ModTime.Format(time.DateOnly) == time.Now().Format(time.DateOnly))
	}

	// ===== 5. 逐行讀 =====
	n, err := countLines(filepath.Join(docsDir, "規格書.txt"))
	if err != nil {
		fmt.Println("讀檔失敗：", err)
		return
	}
	fmt.Println("規格書.txt 有", n, "行")

	// ===== 6. 路徑小工具 =====
	p := filepath.Join("docs", "2026", "規格書.PDF")
	fmt.Println("Base =", filepath.Base(p), "Ext =", filepath.Ext(p), "Dir =", filepath.ToSlash(filepath.Dir(p)))
}
