# MCP 接口

## 客户端配置

客户端以子进程方式启动 `localrdp.exe mcp`，使用 stdio 通信。Claude Desktop 和 Cursor 可使用以下配置，将路径替换为本机 exe：

```json
{
  "mcpServers": {
    "localrdp": {
      "command": "C:\\src\\LocalRDP-go\\build\\windows-amd64\\localrdp.exe",
      "args": ["mcp"]
    }
  }
}
```

一个客户端一个进程，stdin EOF 时退出。启动 MCP 本身不需管理员权限；工具执行时可能启用子会话或需要 [账户特权](手动授予特权.md)。工具清单也可用 `localrdp mcp --help` 查看。

## 工具

| 工具 | 作用 | 参数（默认 / 范围） |
| --- | --- | --- |
| `lrdp_status` | 环境检查 | 无 |
| `lrdp_log` | 日志尾部 | `lines`（120，1–5000）、`level`（INFO/WARN/ERROR）、`grep`、`since_minutes`（0，0–43200） |
| `lrdp_sessions` | WTS 会话列表 | 无 |
| `lrdp_processes` | 按 exe 名过滤进程 | `filter`（`localrdp`） |
| `lrdp_diag` | 环境、会话、进程及最近日志 | `log_lines`（40，1–500） |
| `lrdp_desktop` | 分离启动完整桌面 | `user`、`password`、`password_env`、`width`、`height`、`size`、`scale`、`no_scale_inherit`、`fullscreen`、`title`、`timeout` |
| `lrdp_start` | 在完整桌面内分离启动程序 | `program`（必填）、`args`、`user`、`password`、`password_env`、`workdir` |
| `lrdp_click` | 执行按钮操作 | `button`（必填）、`pid` |
| `lrdp_stop` | 注销子会话 | 无 |

参数规则：

- `lrdp_desktop` 的宽高范围 0–8192，0 为不指定；`scale` 的有效缩放为 100–500，省略或 0 为未指定。`size` 为 `fit` / `fixed` / `scale`，行为见 [显示与输入](使用说明.md#显示与输入)。
- `timeout` 省略时不传，由 CLI 使用默认值；显式整数会夹到 5–3600 秒，包括显式 0。
- 整数参数通常夹到对应区间；这不替代 CLI 对缩放等参数的有效值校验。
- `password_env` 优先于 `password`；后者通过子进程环境变量传递，不进入 argv。
- `lrdp_start` 当前调用 `desktop -- 程序`，程序退出后桌面仍保留；它与 CLI `start` 的收尾行为不同。`args` 按空白拆分，不支持用引号保留含空格的单个参数；工作目录用 `workdir`。
- `lrdp_log` 最多读取尾部 16 MiB；跳过空行，`grep` 不区分大小写，`level` 匹配 `[LEVEL]`。无可解析时间戳的行不受时间过滤。
- `lrdp_click.button` 与 CLI 相同，完整清单用 `localrdp click --list` 查询。`pid` 只用于会话窗口，省略时查找已打开的宿主；主窗口动作要求 GUI 已打开。

## 返回字段

工具结果是 `content[0].text` 内的一段 JSON；工具执行失败带 `isError: true`。

```text
lrdp_status          {version, edition, build, home_edition, elevated,
                     child_sessions_enabled, term_service_running, rdp_listener_enabled,
                     rdp_control_registered, inside_child_session, current_session_id,
                     child_session_id, child_session_alive, transport, transport_state,
                     transport_pipe, fault_code, next_action, ready}
lrdp_log             {path, count, lines}
lrdp_sessions        {sessions: [{id, name, state, user, is_current}]}
lrdp_processes       {filter, processes: [{pid, ppid, name, session_id, threads}]}
lrdp_diag            {status, processes, sessions | sessions_error, log_path,
                     last_lines, warnings, errors}
lrdp_desktop/_start  {pid, command, note}
lrdp_click           {clicked, button?, pid?, reason?}
lrdp_stop            {stopped, session_id?, reason?}
```

- `child_session_id` 无子会话时为 `null`；`transport` 为十六进制状态码。
- `fault_code` 是环境故障代码，空串表示无已知环境故障；`lrdp_diag` 中路径为 `status.fault_code`。连接错误从日志读取，见 [故障代码](故障代码.md)。
- `ready` 表示没有阻塞项，不表示已经连接成功；`next_action` 给出环境处理建议。
- 启动返回 pid 表示子进程已创建，不保证连接或用户程序启动成功；继续查 `lrdp_diag` / `lrdp_log`。
- 会话 `state`：`active`、`connected`、`connect-query`、`shadow`、`disconnected`、`idle`、`listen`、`reset`、`down`、`init`。

## 资源与协议

| URI | 类型 | 内容 |
| --- | --- | --- |
| `localrdp://status` | `application/json` | 同 `lrdp_status` |
| `localrdp://log` | `text/plain` | 日志最后 300 行 |

资源通过 `resources/read` 读取，不支持订阅；需要过滤参数时用工具。

- JSON-RPC 2.0，一行一条消息，无 `Content-Length` 头；末行可以不带换行。
- `initialize` 固定返回协议版本 `2025-06-18`；`serverInfo.version` 为程序版本，构建方式见 [构建与发布](构建与发布.md)。
- `tools.listChanged=false`；`resources.subscribe=false`、`resources.listChanged=false`。
- 支持 `initialize`、`ping`、`tools/list`、`tools/call`、`resources/list`、`resources/read`、`shutdown`、`notifications/initialized`、`notifications/cancelled`。通知不回包。
- 坏 JSON 回 `-32700` 后继续读；未知方法 `-32601`，未知工具或资源 `-32602`，资源读取失败 `-32603`。

## 执行边界与排障

stdout 仅用于协议，运行日志在 `%LOCALAPPDATA%\LocalRDP\localrdp.log`。stdio 无单独鉴权，调用能力取决于启动进程的 Windows 用户。

`lrdp_desktop`、`lrdp_start`、`lrdp_stop` 和 `lrdp_click` 会产生实际操作；按钮可打开、断开、注销会话或清理密码。其余工具只做查询。

先调用 `lrdp_diag`，再按需用 `lrdp_log` 过滤 ERROR 或 `OnDisconnected`。客户端无法调用时，检查 exe 路径、逐行消息格式，以及日志是否出现 `mcp: server up` / `mcp: bad message`。

`clicked=false` 且原因是窗口未打开时，先启动对应窗口；`stopped=false` 且原因是没有活动子会话时，无需清理。程序或桥未启动按 [E301/E302](故障代码.md#e301-要跑的程序没启动) 检查。

新增工具的实现入口见 [代码导读](代码导读.md#扩展入口)。
