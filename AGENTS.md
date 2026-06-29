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

# Project Rules

- 使用繁體中文回覆。
- 修改程式前先說明計畫。
- 不要直接改動 production 設定。
- Go 專案請遵守 gofmt。
- 修改後請執行 `go test ./...`。