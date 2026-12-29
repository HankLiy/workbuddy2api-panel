# FORK 维护说明（HankLiy，上游 misakano7545/workbuddy2api-panel）

本 fork 的上游已于 2026-12-29 从 `linguo2625469/workbuddy2api-panel`（已于 2026-10-21 停止维护）
切换为 [`misakano7545/workbuddy2api-panel`](https://github.com/misakano7545/workbuddy2api-panel)。

## 当前分支策略：上游官方代码 + 一处极薄的「托盘开机自启开关」补丁

`main` = 上游 `misakano` 代码 + 以下内容（除此之外**不改上游任何代码**）：

| 文件 | 性质 | 作用 |
|---|---|---|
| `FORK.md` | 新增文件 | 本说明（上游不动它，同步零冲突） |
| `cmd/server/autostart_windows.go` | 新增文件 | 自启逻辑：读写 HKCU `...\Run` 的 `wb2api-panel` 值，通过 `%APPDATA%\workbuddy2api\wb2api-autostart.vbs` 静默拉起本进程（开机自启时不弹浏览器；手动双击 exe 仍正常打开面板） |
| `cmd/server/desktop_windows.go` | 3 处小改（常量 `trayIDAutoStart`/`mfChecked`、菜单项 `开机自启`、点击分支） | 在原生托盘菜单加入可勾选的「开机自启」 |
| `scripts/build-windows.ps1` | 新增脚本 | 本地编译 Windows `wb2api.exe`（`-ldflags "-w -H=windowsgui"`，`-H=windowsgui` 无黑窗；不带 `-s` 以减少杀软误报） |
| `README.md` / `.gitattributes` | README 替换为精简快速上手 + `.gitattributes` 设 `README.md merge=ours` | 合并上游时不带入上游 96KB 长文 README，也不产生 README 冲突 |

不依赖任何第三方新包（`golang.org/x/sys/windows/registry` 属于上游已有依赖 `x/sys`），`go.mod`/`go.sum` 与上游完全一致。

## 远程与同步

首次（或重新 clone）后需设置一次本地 merge driver，使 `README.md merge=ours` 生效（缺失时 git 无法执行自定义 merge driver）：

```bash
git config merge.ours.driver true
```

- `origin`（SSH）= `git@github.com:HankLiy/workbuddy2api-panel.git`（上游指向 `misakano7545`）
- `upstream`（HTTPS，只读拉取）= `https://github.com/misakano7545/workbuddy2api-panel.git`

```bash
git checkout main
git fetch --no-tags upstream main
git merge upstream/main
# 若 desktop_windows.go 有小冲突：保留上游菜单改动 + 保留 trayIDAutoStart 那 3 处即可
powershell -ExecutionPolicy Bypass -File scripts/build-windows.ps1   # 或直接 go build -ldflags "-w -H=windowsgui" -o dist/wb2api.exe ./cmd/server
git push origin main
```

注意：
1. 若 fork 关系已改为从 `misakano7545` fork，网页「Sync fork」同步的就是新上游（同步的是上游最新 main，记得合并后重新本地编译，因为官方包/纯上游代码不含自启托盘补丁）。
2. **不要给 `origin` 推 `v*` tag**，会触发 CI 发布 Release。也不要依赖面板里的「在线更新」：
   在线更新会用官方二进制覆盖本地自定义编译的 `wb2api.exe`，导致托盘的「开机自启」菜单消失。
   需要新版时先合 `upstream/main`，重新运行构建脚本，再替换 `D:\App\wb2api\wb2api.exe`。

## 旧 fork 历史

旧代码（旧自写托盘 `cmd/tray`、外挂 `internal/responses`、自定义代理池）留档在远程分支
**`archive/linguo-fork-main`**（`de58cdf`），相关功能在新上游均已内置，故未合入当前 `main`。

## 本机部署（Windows）

- 目录：`D:\App\wb2api`，主程序 `wb2api.exe`（自带托盘 + 自启开关补丁）。
- `config.json` 中 `auth_dir = D:/App/wb2api/auths`、`state_file = D:/App/wb2api/data/state.json`（绝对路径，原地读旧账号，不迁往 `%APPDATA%`）。
- 开机自启：由托盘右键菜单的「开机自启」控制（对应注册表 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `wb2api-panel` 值）。
- 未设置任何持久用户/系统环境变量。
