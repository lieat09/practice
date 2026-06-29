# AGENTS

## Repo Shape
- This repository is currently a single Go module with no subpackages, app code, or task runner config checked in yet.
- Module path: `go-playground` (`go.mod`).
- Go version in `go.mod`: `1.26.4`.

## Working Rules
- Check the repo root before assuming standard commands exist: there is no `README`, `Makefile`, `Taskfile`, CI workflow, or alternate instruction file in the current tree.
- Do not invent project scripts like `make test` or `task lint`; use direct `go` commands when code is added.

## Verification
- Default verification for future Go changes should be targeted `go` commands from the repo root, based on what exists at the time, for example `go test ./...` once packages or tests are present.

# Go Learning Rules

- 使用繁體中文說明。
- 目標是教我學會 Go，不是直接幫我完成所有程式。
- 每次說明請包含：
  1. 概念解釋
  2. 最小範例
  3. 我應該自己完成的練習
- 修改程式前，先列出你打算修改哪些檔案。
- Review code 時，先不要直接修改。
- Go 程式必須執行 gofmt。
- 修改後請執行 go test ./...。
- 初期不要使用 Gin、GORM、Cobra 等框架，優先使用標準函式庫。