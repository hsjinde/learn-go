// Package textutil 放和文字處理有關的小工具。
package textutil

import "strings"

// DefaultChunkSize 匯出的常數，外面用 textutil.DefaultChunkSize
const DefaultChunkSize = 5

// Chunk 把文字依空白切成每 size 個字一組
func Chunk(text string, size int) [][]string {
	words := strings.Fields(text)
	var chunks [][]string
	for start := 0; start < len(words); start += size {
		end := min(start+size, len(words))
		chunks = append(chunks, words[start:end])
	}
	return chunks
}
