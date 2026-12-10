# learn-go

先學 Go 基礎、再做 **nas-doc-search**（地端 AI 文件搜尋）的學習紀錄。

- 背景：會 Python，Go 初學者
- 環境：Windows 11、PowerShell、VS Code、Go 1.27.4
- 教學計畫與規則：[CLAUDE.md](CLAUDE.md)

## 學習進度

> 這張表是進度的唯一來源。每完成一題練習（通過 review），就把該列的「練習」改成 ✅ 並填日期。

| 課 | 主題 | 範例 | 練習 | 通過日期 | 對應專案用途 |
|---|---|---|---|---|---|
| 01 | 程式結構、變數、型別、零值、常數、fmt | [lesson01](go-basics/lesson01/main.go) | ✅ [exercise01](go-basics/exercise01/main.go) | 2026-11-13 | 一切的基礎 |
| 02 | if / for / switch | [lesson02](go-basics/lesson02/main.go) | ✅ [exercise02](go-basics/exercise02/main.go) | 2026-11-18 | 依副檔名分派、切 chunk、失敗重試 |
| 03 | slice、map、range | [lesson03](go-basics/lesson03/main.go) | ⏳ [exercise03](go-basics/exercise03/main.go) | | 存檔案清單、hash 對照表 |
| 04 | 函式、多回傳值、error 處理 | [lesson04](go-basics/lesson04/main.go) | ⬜ [exercise04](go-basics/exercise04/main.go) | | 「錯誤一律處理」的規範 |
| 05 | struct、method、pointer | [lesson05](go-basics/lesson05/main.go) | ⬜ [exercise05](go-basics/exercise05/main.go) | | 定義 `File{Path, Size, ModTime}` |
| 06 | interface | [lesson06](go-basics/lesson06/main.go) | ⬜ [exercise06](go-basics/exercise06/main.go) | | `Extractor` 介面設計 |
| 07 | package、大小寫匯出、專案結構 | [lesson07](go-basics/lesson07/main.go) | ⬜ [exercise07](go-basics/exercise07/main.go) | | `internal/store`、`internal/watcher` 拆分 |
| 08 | 檔案操作、`filepath.WalkDir`、`filepath.Join` | [lesson08](go-basics/lesson08/main.go) | ⬜ [exercise08](go-basics/exercise08/main.go) | | 階段 1 的資料夾掃描 |
| 09 | goroutine、channel、`sync.WaitGroup` | [lesson09](go-basics/lesson09/main.go) | ⬜ [exercise09](go-basics/exercise09/main.go) | | 限制 worker 數量的任務佇列 |
| 10 | `net/http`、JSON | [lesson10](go-basics/lesson10/main.go) | ⬜ [exercise10](go-basics/exercise10/main.go) | | `GET /files` API |
| 11 | testing | [lesson11](go-basics/lesson11/main.go) | ⬜ [exercise11](go-basics/exercise11/main.go) | | 評估工具、程式品質 |

圖例：✅ 通過 review　⏳ 進行中　⬜ 未開始

**建議順序**：照課號一課一課來。每課先讀範例、跑一次、改改看，再寫練習題；不要一次讀完全部。

## 每一課怎麼上

1. 打開 `lessonNN/main.go`，先讀最上面的「為什麼這樣設計」和「在 nas-doc-search 哪裡會用到」
2. 執行範例，對照註解看輸出（註解裡有 Python 寫法對照）
3. 打開 `exerciseNN/main.go`，題目和「預期輸出」寫在檔案最上面
4. 寫完後跑下面三個指令，都沒問題再貼回來 review
5. Review 通過 → 更新上面的進度表 → commit + push

## 常用指令

全部在 `go-basics` 資料夾底下執行：

```powershell
cd "D:\learn go\go-basics"
```

```powershell
go run ./lesson04
```

```powershell
go run ./exercise04
```

```powershell
go vet ./...
```

```powershell
gofmt -l .
```

特殊的課：

| 課 | 指令 | 說明 |
|---|---|---|
| 07 | `go doc ./lesson07/internal/store` | 看 package 的說明文件 |
| 10 | `go run ./lesson10 serve` | 真的開在 http://localhost:8080，另開視窗用 `curl.exe http://localhost:8080/files` 測試，Ctrl+C 結束 |
| 11 | `go test -v ./lesson11` | 跑測試；`go test -cover`、`go test -bench .` 見 lesson11 註解 |
| 11 | `go test -v ./exercise11` | 練習 11 的測試要自己寫 |

## 資料夾結構

```
D:\learn go\
  README.md               ← 本檔（學習進度）
  CLAUDE.md               ← 教學計畫與規則
  go-basics\              ← Go module：gobasics
    go.mod
    lessonNN\main.go      ← 課堂範例
    exerciseNN\main.go    ← 練習題（題目在檔案開頭）
    lesson07\internal\    ← 第 7 課的子 package
    lesson11\*_test.go    ← 第 11 課的測試檔
```

## 完成基礎之後

回到 nas-doc-search 專案階段 1：掃描資料夾存 SQLite（`modernc.org/sqlite`）、fsnotify 監控、`GET /files` API、Dockerfile。

官方文件：<https://go.dev/doc>
