// 測試檔：檔名一定要以 _test.go 結尾，go build / go run 會忽略它，只有 go test 會編譯。
// Python 的 pytest：test_chunk.py 裡寫 def test_xxx(): assert ...
// Go：xxx_test.go 裡寫 func TestXxx(t *testing.T)，沒有 assert，用 if + t.Errorf

package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// ===== 1. 最基本的測試：函式名稱 TestXxx，參數 *testing.T =====
func TestIsSupported_PDF(t *testing.T) {
	if !IsSupported("規格書.PDF") {
		// t.Errorf：記錄失敗，但「繼續」跑完這個測試（像 pytest 的 check）
		t.Errorf("IsSupported(%q) = false，預期 true", "規格書.PDF")
	}
}

// ===== 2. table-driven test：Go 最常見的測試寫法 =====
// 把「輸入 → 預期輸出」列成表格，一個 for 迴圈跑完全部
// Python：@pytest.mark.parametrize("path, want", [...])
func TestIsSupported(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"a.pdf", true},
		{"b.DOCX", true},
		{"notes/c.md", true},
		{"d.txt", true},
		{"logo.png", false},
		{"沒有副檔名", false},
		{".pdf.bak", false},
	}
	for _, tt := range tests {
		// t.Run 開「子測試」，失敗時會顯示是哪一筆，也可以單獨執行某一筆
		t.Run(tt.path, func(t *testing.T) {
			if got := IsSupported(tt.path); got != tt.want {
				t.Errorf("IsSupported(%q) = %v，預期 %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		text string
		size int
		want [][]string
	}{
		{"剛好整除", "a b c d", 2, [][]string{{"a", "b"}, {"c", "d"}}},
		{"最後一塊比較短", "a b c d e", 2, [][]string{{"a", "b"}, {"c", "d"}, {"e"}}},
		{"size 比字數大", "a b", 10, [][]string{{"a", "b"}}},
		{"空字串", "", 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Chunk(tt.text, tt.size)
			if err != nil {
				// t.Fatalf：失敗並「立刻停止」這個子測試（後面拿 got 比對已經沒意義）
				t.Fatalf("Chunk(%q, %d) 回傳錯誤：%v", tt.text, tt.size, err)
			}
			// slice 不能用 == 比較；二維 slice 用 slices.EqualFunc + slices.Equal
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Chunk(%q, %d) = %v，預期 %v", tt.text, tt.size, got, tt.want)
			}
		})
	}
}

// ===== 3. 測試錯誤路徑：錯誤也是規格的一部分 =====
func TestChunk_BadSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		_, err := Chunk("a b c", size)
		if !errors.Is(err, ErrBadSize) {
			t.Errorf("Chunk(size=%d) 的錯誤 = %v，預期 ErrBadSize", size, err)
		}
	}
}

// ===== 4. 測試 HTTP handler：httptest.NewRecorder 不用真的開 port =====
func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder() // 假的 ResponseWriter，會記下寫了什麼

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("狀態碼 = %d，預期 %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q，預期 %q", got, "ok")
	}
}

// ===== 5. benchmark：量效能（Python 的 timeit）=====
// 執行：go test -bench . ./lesson11
func BenchmarkChunk(b *testing.B) {
	text := "地端 AI 文件 搜尋 把 文件 切成 小塊 再 做 向量化"
	for b.Loop() { // Go 1.24+ 的寫法，會自動決定要跑幾次
		_, _ = Chunk(text, 3)
	}
}
