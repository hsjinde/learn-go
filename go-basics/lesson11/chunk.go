package main

import (
	"errors"
	"path/filepath"
	"strings"
)

// ErrBadSize chunk 大小不合法
var ErrBadSize = errors.New("chunk 大小必須大於 0")

// Chunk 把文字依空白切成每 size 個字一組。被測試的函式。
func Chunk(text string, size int) ([][]string, error) {
	if size <= 0 {
		return nil, ErrBadSize
	}
	words := strings.Fields(text)
	var chunks [][]string
	for start := 0; start < len(words); start += size {
		end := min(start+size, len(words))
		chunks = append(chunks, words[start:end])
	}
	return chunks, nil
}

// IsSupported 判斷副檔名是否支援（大小寫不分）。被測試的函式。
func IsSupported(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pdf", ".docx", ".txt", ".md":
		return true
	}
	return false
}
