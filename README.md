# WorkBuddy2API Panel（HankLiy 自用 Fork）

把腾讯 WorkBuddy（CodeBuddy）账号变成 OpenAI 兼容 API 的多账号网关，自带 Web 管理面板与 Windows 系统托盘。

本仓库基于持续维护的上游 **[misakano7545/workbuddy2api-panel](https://github.com/misakano7545/workbuddy2api-panel)**（原始链路：`Sliverkiss/workbuddy2api` → `linguo2625469/workbuddy2api-panel` → `misakano7545`）。

本 fork 与上游的差别很小：在 Windows 托盘菜单里多了两个勾选项——**「开机自启」**与**「自动打开面板」**（默认开），其余全部跟随上游。

---

## 一、Windows 快速上手

### 1. 准备程序（两种方式任选）

- **方式 A：用上游官方包（最省事，但没有托盘「开机自启」菜单）**
  到上游 [Releases](https://github.com/misakano7545/workbuddy2api-panel/releases) 下载最新的
  `wb2api-panel-<日期版本>-windows-amd64.zip`，解压得到 `wb2api.exe`。
  > ⚠️ 不要用本仓库页面上的旧 Release `v1.13.0`——那是旧上游 `linguo` 时期留下的老包。

- **方式 B：用带「托盘开机自启」补丁的版本（自行编译，1 分钟即可）**
  本机装好 Go **1.26.10 或以上**（无需配置第三方依赖），克隆本仓库后在仓库根目录执行：
  ```powershell
  # 方法 1：直接 go build（产物在当前目录 wb2api.exe，注入版本号）
  $env:CGO_ENABLED = "0"
  $ver = "$(git describe --tags --abbrev=0)-panel"
  go build -ldflags "-w -H=windowsgui -X main.appVersion=$ver" -o wb2api.exe ./cmd/server

  # 方法 2：运行脚本（产物在 dist\wb2api.exe）
  powershell -ExecutionPolicy Bypass -File scripts/build-windows.ps1
  ```

### 2. 启动与添加账号

1. 把 `wb2api.exe` 放进一个固定目录（例如 `D:\App\wb2api`），**双击运行**：
   - 不会弹 cmd 黑窗，自动用浏览器打开管理面板，右下角常驻系统托盘。
   - 首次运行会在同目录自动生成 `config.json`（内含随机生成的 `api_key`），并在 `auths/`、`data/` 下存放凭证与运行数据。
2. 打开面板地址：`http://127.0.0.1:7863/panel/`，用 `config.json` 里的 `api_key` 登录。
3. 在面板「账号池」里点击 **添加账号 / OAuth 登录**，按提示在浏览器里授权 WorkBuddy 账号，凭证会自动落盘并进入账号池。

### 3. 客户端接入

在客户端（NextChat、Cherry Studio、Dify 等）添加 OpenAI 兼容供应商：

```ini
API Base URL = http://127.0.0.1:7863/v1
API Key      = <config.json 里的 api_key>
```

Codex CLI 使用原生 Responses 接口，编辑 `~/.codex/config.toml`：

```toml
model_provider = "wb2api"

[model_providers.wb2api]
name = "wb2api"
base_url = "http://127.0.0.1:7863/v1"
wire_api = "responses"
requires_openai_auth = true
# 在 ~/.codex/auth.json 或环境变量里配置 api_key
```

**模型名注意**：`/v1/models` 返回的模型带 `cn:` / `global:` 前缀（如 `cn:deepseek-v4.1-flash`、`global:...`），代表国内站/国际站两个不同账号域。客户端不带前缀的裸模型名**默认走国内版（CN）**；想改默认走向可在面板配置 `models.bare_realm` 或「模型映射」。

### 4. 托盘菜单与开机自启（本 fork 特色）

右键右下角托盘图标可以看到：

- 剩余积分 / 今日消耗积分
- 打开控制台 / 打开账号目录
- **开机自启**（本 fork 添加）：打勾即开启，取消打勾即关闭。开启后每次登录 Windows 会静默启动网关（不带黑窗），凭证与数据仍读当前程序目录。
- **自动打开面板**（本 fork 添加，**默认开启**）：控制每次启动进程时是否自动弹出浏览器打开管理面板。关掉后即使启动网关也不会弹网页，想看面板时点「打开控制台」即可。（下次启动进程时生效；开关状态存在当前用户注册表 `HKCU\Software\workbuddy2api` 下，不改系统/用户环境变量。）
- 退出（优雅停机并保存状态）

---

## 二、更新与同步上游

本仓库不依赖面板里的「在线更新」——官方包覆盖后会丢失本 fork 的「开机自启」托盘补丁。升级方法：

```powershell
git checkout main
git fetch --no-tags upstream main
git merge upstream/main        # 若冲突主要在 desktop_windows.go，保留 trayIDAutoStart 那几行即可

$env:CGO_ENABLED = "0"
$ver = "$(git describe --tags --abbrev=0)-panel"
go build -ldflags "-w -H=windowsgui -X main.appVersion=$ver" -o wb2api.exe ./cmd/server
```

然后在托盘菜单点「退出」停掉旧进程，用新生成的 `wb2api.exe` 覆盖部署目录里的同名文件，再双击启动。

> 提示：`main` 已通过 `.gitattributes` 设置 `README.md merge=ours`，合并上游时永远保留这份精简 README 而不冲突（新克隆仓库需执行一次 `git config merge.ours.driver true`）。维护细节见 [FORK.md](FORK.md)。

---

## 三、更多功能文档与说明

- 完整功能、配置字段、定时任务与接口说明（随上游更新）：
  **[上游 README →](https://github.com/misakano7545/workbuddy2api-panel#readme)**
- 支持的接口：
  - `POST /v1/chat/completions`（OpenAI Chat）
  - `POST /v1/responses`（OpenAI Responses / Codex）
  - `POST /v1/messages`（Anthropic Messages）
  - `GET /v1/models`
  - `GET /v1/credits`（**本 fork 添加**，别名 `GET /v1/balance`）：简洁余额查询接口，读缓存毫秒返回，用 `Authorization: Bearer <api_key>` 鉴权。支持 `?realm=cn` / `?realm=global` 只查单域。返回 `available`（可用积分）、`quota`（总额度）、`today_used`（今日已用）、`by_realm` 以及每个账号的积分/即将过期积分/到期时间/状态。例如：
    ```bash
    curl -H "Authorization: Bearer <api_key>" http://127.0.0.1:7863/v1/credits
    ```
- 本仓库为**个人自用** fork，不提供商业支持，也不面向公众提供中转额度。非官方网关存在被上游风控/限制/封号的风险，请勿使用主账号承担风险、勿公网无鉴权暴露或转售额度。

## License

MIT（沿用上游许可，见 [LICENSE](LICENSE)）。感谢 Sliverkiss、linguo2625469、misakano7545 及社区贡献者。
