# FORK 维护说明（HankLiy，2026-12-29 起切换到 misakano 上游）

本 fork 的上游已于 2026-12-29 从 `linguo2625469/workbuddy2api-panel`（已于 2026-10-21 宣布停止维护）
切换为 [`misakano7545/workbuddy2api-panel`](https://github.com/misakano7545/workbuddy2api-panel)。

## 当前分支策略：零代码补丁跟随上游

- 仓库只有一条主分支 `main`，内容 = 上游 `misakano` 代码 + 本文件（`FORK.md`），**不修改任何上游代码**。
- 直接采用上游官方构建好的 Windows Release（`wb2api.exe` 自带系统托盘与在线更新），日常不需要本地编译
  （若自行编译需注意上游 `go.mod` 要求的 Go 版本）。
- 远程：
  - `origin`（SSH）= `git@github.com:HankLiy/workbuddy2api-panel.git`
  - `upstream`（HTTPS，只读拉取）= `https://github.com/misakano7545/workbuddy2api-panel.git`

### 重要提醒

1. **不要点 GitHub 网页上的「Sync fork」按钮**：GitHub 上 fork 的父仓关系仍指向旧的 `linguo2625469`，
   点它会把已停更的旧上游合并回来。同步一律走下面的命令行。
2. **不要给 `origin` 推 `v*` tag**：上游 CI（`go-binaries.yml`）会在 `v*` tag 上创建 Release；
   如果以后想同步上游 tag 到本地留档，仅本地保留即可（注意旧本地 tag `v1.13.0` 属于旧历史，与上游同名 tag 不同）。

## 旧 fork 历史与自定义功能的去向

旧代码留档在远程分支 **`archive/linguo-fork-main`**（`de58cdf`，tag `v1.13.0`）。本地旧 tag
`v1.11.8` / `v1.11.9` / `v1.13.0` 也仍指向旧历史。

旧 fork 的自定义改动在新上游里均已被原生能力取代，因此全部退役（未合入当前 `main`）：

| 旧自定义改动 | 新上游对应能力 |
|---|---|
| `cmd/tray/` 独立托盘启动器 | 官方 `wb2api.exe` 以 `-H=windowsgui` 构建，内置系统托盘（显示剩余/今日积分、打开控制台、打开凭证目录、优雅退出） |
| `internal/responses/` 外挂 `/v1/responses` | 上游原生 `POST /v1/responses`（同时支持 `/v1/chat/completions` 与 `/v1/messages`） |
| 自定义代理池 / 按账号代理 / 错峰提交 | 上游内置 `proxypool` 与 `schedule.jitter_minutes` / `account_spread_minutes` |

## 同步上游（想要新功能/协议修复时）

推荐按上游 Release tag 或定期合入 `upstream/main`（merge 方式）：

```bash
git checkout main
git fetch --no-tags upstream main
git merge upstream/main
git push origin main
```

推送走 SSH（`gh` 登录时已选 SSH 协议，本地 `origin` 也是 SSH 地址，无需 HTTPS 凭据助手）。

## 本机部署（Windows）

- 部署目录：`D:\App\wb2api`
  - `wb2api.exe`：官方 Release 二进制（自带托盘，双击无黑窗）。
  - `config.json` / `auths/` / `data/`：沿用原配置与账号；`auth_dir` 与 `state_file` 在配置中写为绝对路径，
    避免上游 Windows 默认凭证目录迁移逻辑改变位置。
- 旧托盘 `wb2api-tray.exe` 与旧版 `wb2api.exe` 已备份到 `D:\App\wb2api\_backup_linguo_20261229\`。
- 开机自启：启动项快捷方式 `wb2api.lnk` 直接拉起 `D:\App\wb2api\wb2api.exe`。
- 环境变量：用户级 `WB2A_NO_BROWSER=1`（开机自启时不自动弹浏览器；点击托盘「打开控制台」仍可正常打开）。
- 更新方式：平时可直接在 Web 面板里手动触发在线更新（默认 `update.auto_enabled=false`），或用新 Release 的
  `wb2api.exe` 覆盖部署目录中的同名文件后重启。作者迭代很快且含 AI 辅助合并，建议不要追每天的最新 tag，挑稳定版本更新。
