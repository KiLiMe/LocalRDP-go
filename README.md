# LocalRDP

在 Windows 上为当前用户打开一个带 Explorer 的完整第二桌面，显示与输入分属不同会话，文件、用户配置和已装软件共享。子会话不提供安全隔离。

需要 Windows 10 / 11 专业版或具有 RDP 服务端的版本；家庭版不可用。全机同时只能有一个子会话。

## 快速启动

从 [Releases](https://github.com/KiLiMe/LocalRDP-go/releases) 下载 `localrdp.exe`，双击打开界面，填写账号密码后点「打开子会话」。首次启用系统子会话功能需要一次 UAC 确认。

也可从源码构建：

```pwsh
pwsh .\Scripts\build.ps1
.\build\windows-amd64\localrdp.exe
```

## 文档

- [使用说明](docs/使用说明.md)：GUI、命令行、显示设置、会话与数据管理。
- [构建与发布](docs/构建与发布.md)：依赖、构建、测试、资源与 CI。
- [MCP 接口](docs/MCP.md)：AI 客户端配置、工具与资源。
- [故障代码](docs/故障代码.md)：按错误代码或症状排障。
- [手动授予特权](docs/手动授予特权.md)：跨会话启动程序及文件剪贴板所需的账户权限。
- [代码导读](docs/代码导读.md)：模块边界、进程链路与实现约束。

## 许可

基于 [charles-cty/LocalRDP](https://github.com/charles-cty/LocalRDP)（MIT）的纯 Go 重写，嵌宿 `mstscax.dll` 并使用非公开属性 `ConnectToChildSession`。本项目同样按 [MIT](LICENSE) 分发。
