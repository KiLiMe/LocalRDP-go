# AGENTS.md

## 路径

根目录的文档只有 `README.md` 与本文件，其余放 `docs/`。完整目录、包职责和进程链路见 [代码导读](docs/代码导读.md)，构建与检查命令见 [构建与发布](docs/构建与发布.md)。

## 约定

- 始终以干净、模块化的方式写代码，职责分离。若需求无法自然融入现有架构，需要先重构，提前停下来说明。
- 分层方向为 `app → ui → store → i18n`。`app` 不 import `rdp`，GUI 通过 `exec` 本 exe 的子命令操作会话；`rdp` 不 import `app`/`ui`，唯一例外是 `internal/rdp/gui_shim.go` 调 `app.Run`。
- 只支持 Windows；Win32 调用走 `internal/win32` 与 `github.com/lxn/win`。
- 一个事实只写一处。新增文档放 `docs/`，并更新 `docs/代码导读.md` 的目录树及 README 导航。示例路径用 `C:\src\LocalRDP-go`，不写本机路径、用户名和机器名。
- 界面文案只改 `locales/en.json` 与 `locales/zh-Hans.json`，随后跑 `go tool mygo generate`。不手改生成物 `locales/catalog_gen.go`；代码使用 `locales.Settings()` 等 accessor。
- 版本只改 `mygo.json` 的 `version`，使用 SemVer；资源由 mygo 注入，不手工添加 `.syso`。构建、资源生成和 tag 发布按 [构建与发布](docs/构建与发布.md) 执行。
- 新增已知故障时，同时更新 `internal/fault/fault.go` 的常量与一句话，以及 `docs/故障代码.md` 的总表和对应章节；`internal/fault/fault_test.go` 检查覆盖。界面只显示代码与一句话，不把故障码当作进程退出码。
- 提交前执行 `go vet ./...`、`gofmt -l .`（有输出即失败）、`pwsh .\Scripts\build.ps1 -Test`。改动窗口代码后重启 GUI 再验证；实时会话测试的条件见 [构建与发布](docs/构建与发布.md#测试)。
