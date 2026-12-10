// Package store 負責保存檔案清單（第 7 課範例：真正的專案會存進 SQLite）。
//
// 慣例：
//   - package 名稱 = 資料夾名稱，全小寫、單字、不要底線
//   - 每個 package 開頭寫一行「Package xxx ...」的說明（go doc 會讀這行）
package store

import (
	"errors"
	"slices"
	"strings"
)

// File 大寫開頭 → 匯出（exported），其他 package 可以用 store.File
type File struct {
	Path string
	Size int64
	hash string // 小寫 → 只有 store 這個 package 裡面看得到
}

// ErrNotFound 匯出的錯誤，呼叫端可以用 errors.Is(err, store.ErrNotFound) 判斷
var ErrNotFound = errors.New("找不到檔案")

// Store 匯出型別，但欄位全部小寫 → 外面只能透過 method 操作，不能亂改內部資料
type Store struct {
	files map[string]File
}

// New 建構函式。因為呼叫時會寫成 store.New()，所以不用叫 NewStore
func New() *Store {
	return &Store{files: make(map[string]File)}
}

// Add 新增或更新一個檔案
func (s *Store) Add(path string, size int64) {
	s.files[normalize(path)] = File{Path: path, Size: size, hash: fakeHash(path)}
}

// Get 依路徑查詢；找不到回傳 ErrNotFound
func (s *Store) Get(path string) (File, error) {
	f, ok := s.files[normalize(path)]
	if !ok {
		return File{}, ErrNotFound
	}
	return f, nil
}

// List 依路徑排序後回傳所有檔案
func (s *Store) List() []File {
	out := make([]File, 0, len(s.files))
	for _, f := range s.files {
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// Hash 外面讀不到 hash 欄位，但可以透過匯出的 method 讀（唯讀）
// 慣例：getter 直接叫 Hash()，不叫 GetHash()
func (f File) Hash() string { return f.hash }

// normalize 小寫開頭 → 未匯出的內部工具函式
func normalize(path string) string {
	return strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
}

// fakeHash 假的 hash，只是示範用（真正的專案會用 crypto/sha256）
func fakeHash(path string) string {
	return "h" + string(rune('a'+len(path)%26))
}
