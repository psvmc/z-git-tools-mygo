# ZGit (z-git-tools-mygo)

基于 **Go + [mygo](https://github.com/egoist/mygo) 原生 UI** 的桌面 Git 管理工具，是 [z-git-tools-wails](https://gitee.com/psvmc/z-git-tools-wails) 的 mygo 重写版，功能与界面保持一致，当前版本 `1.10.0`。界面参考 SourceTree，侧重轻量高效：提交时直接填写提交信息即可完成提交，不强制浏览代码 diff。

原生 UI 意味着不依赖 WebView2 / WebKit、也不需要 Node.js 与前端构建，单个 Go 程序即可运行。

## 功能概览

### 仓库与标签页

- 打开本地 Git 仓库、克隆远程仓库；所选目录不是仓库时可一键 `git init`
- **多标签页**同时管理多个仓库，标签页显示待提交 / 与远程不一致状态（橙色圆点）
- 启动时恢复上次打开的标签页与激活仓库
- 最近仓库列表（最多 20 条）：支持搜索、显示本地改动与目录缺失状态、一键批量刷新状态
- 顶部 **批量同步**：一次获取并同步全部已打开仓库，汇总获取失败、同步失败与本地不一致的仓库
- 统一线性图标风格 + 亮色 / 暗色主题

### 工作区

- 查看已暂存、未暂存、未跟踪文件
- 单文件 / 批量暂存、取消暂存、丢弃更改，以及全部暂存 / 全部取消
- **直接提交**，支持 **提交并推送**（带三步骤进度浮层）
- 暂存 / 提交遇到超大文件时弹出确认提示
- 双击文件查看内嵌 diff；冲突文件双击用默认编辑器打开，右键菜单支持查看差异、暂存、丢弃、在编辑器中打开、复制路径
- 工作区与历史定时自动刷新，间隔可配置（默认 10 秒，最小 3 秒）

### 分支与标签

- 切换、创建、重命名、删除分支；删除远程分支
- 查看本地 / 远程分支及 ahead、behind 状态
- 标签列表，创建、删除、推送标签
- 在历史记录中基于某次提交：创建分支、创建标签、合并、重置当前分支、检出

### 远程与同步

- 获取（Fetch）、拉取（Pull）、推送（Push）
- 推送对话框：选择远程、勾选要推送的分支映射、是否推送标签、是否强制推送
- 远程仓库管理（添加 / 删除 / 修改 URL）
- 未配置上游时自动尝试 `git push -u`；推送被拒绝时提示先获取或拉取

### 提交历史

- VS Code 风格提交图，分支与合并可视化
- 按提交信息、作者、短哈希、分支 / 标签名即时筛选
- 作者列以胶囊标签展示：当前 Git 用户为主色，其他作者按身份哈希分配固定色调（亮 / 暗两套配色）
- 提交详情：作者、时间、文件增删统计，点击文件查看该提交中的差异
- 侧边栏点击分支 / 标签可定位到对应提交

### 其他

- **提交日志查询**：按提交人与日期区间（默认本周一至今）输出提交消息
- **单实例运行**：应用已打开时再次启动不会重复开启，而是唤起并激活已有窗口（最小化时自动还原）
- 在文件管理器中打开项目文件夹、用配置的编辑器打开文件、复制路径
- Git 用户信息、Git 凭据（凭据管理器）设置
- 系统设置：主题、自动刷新间隔、默认编辑器、当前版本与作者信息；首页可设置默认主分支（同步写入 `git config --global init.defaultBranch`）

### 应用内更新

- 启动后静默检测一次新版本，发现更新时弹窗提示
- 系统设置中「软件更新」可手动检查；开发构建会提示不支持自动更新
- 弹窗展示版本对比与更新日志，支持 **跳过该版本**、**稍后**、**立即更新**
- 立即更新会下载并校验签名、显示下载进度，完成后自动重启进入新版本

## 技术栈

| 层级 | 技术 |
|------|------|
| 桌面壳 / UI | [mygo](https://github.com/egoist/mygo) `v1.0.0-beta.12`（原生控件，无 WebView、无 cgo） |
| 后端 | Go 1.27，调用系统 `git` 命令 |
| 打包 | mygo CLI：Windows 安装包（NSIS）、Linux deb/rpm/tar.gz、macOS .app/dmg |
| 提交图 | 自研泳道布局，`ui` 元素直接绘制连线 |
| 应用内更新 | mygo 签名更新（Ed25519），清单 `update-<target>.json` + 签名归档 |

## 环境要求

- **Go** 1.27+
- **Git**（需在 `PATH` 中可用）
- 构建安装包时 Windows 需要 [NSIS](https://nsis.sourceforge.io/)（`makensis` 不在时 mygo 会自动下载）
- 无需 Node.js、无需 WebView 运行时

mygo CLI 通过 `go.mod` 的 `tool` 指令提供，无需单独安装：

```
tool github.com/egoist/mygo/cmd/mygo
```

## 快速开始

```bash
# 运行（开发调试）
go run ./app

# 构建当前平台可执行文件（含 Windows 安装包）
go tool mygo build -platform windows/amd64

# 只出可执行文件，不生成安装包
go tool mygo build -platform windows/amd64 -skip-installer

# Linux
go tool mygo build -platform linux/amd64

# macOS（dmg 只能在 macOS 上生成）
go tool mygo build -platform darwin/universal
```

产物位于 `build/<os>-<arch>/`（已在 `.gitignore` 中忽略）：

| 平台 | 主要产物 |
|------|----------|
| Windows | `ZGit.exe`、`z-git-tools-setup-<版本>-amd64.exe` |
| Linux | `z-git-tools`、`z-git-tools_<版本>_amd64.deb`、`z-git-tools-<版本>-1.x86_64.rpm`、`z-git-tools-<版本>-linux-amd64.tar.gz` |
| macOS | `ZGit.app`、`z-git-tools-<版本>.dmg` |

可用 `-version <tag>` 覆盖 `mygo.json` 中的版本号，使产物名与发布 tag 一致。

## 发布（GitHub Actions）

### 版本号规则

版本号形如 `主.次.修订`（如 `1.9.0`），每次发布同时改 `mygo.json`、`app/version.go` 与 `CHANGELOG.md`：

- **新增功能**：中间位加 1，修订位归零（如 `1.8.16` → `1.9.0`）
- **仅样式调整或 BUG 修正**：第三位加 1（如 `1.8.16` → `1.8.17`）
- 同一次发布里既有新功能又有样式/修复时，按新增功能处理

工作流：`.github/workflows/release-all.yml`（与上级项目同名），三平台矩阵构建后发布到**当前仓库**的 GitHub Release：

1. 更新 `mygo.json` 的 `version`、`app/version.go` 的 `Version` 与 `CHANGELOG.md`（必须包含 `## <版本>` 小节，否则构建会报错），提交推送
2. 创建并推送 tag：**必须以 `v` 开头**（应用内更新的清单地址是 `releases/download/v<版本>/…`）：

```bash
git tag v1.9.2
git push origin v1.9.2
```

3. 触发工作流（也可在 Actions 页面手动运行 `Release All Platforms`，`tag` 填相同值）：

```bash
gh workflow run release-all.yml --ref main -f tag=v1.9.2
gh run list --workflow=release-all.yml --limit 1
# 拿到运行 ID 后跟踪进度
gh run watch <run-id>
```

发布说明由 `git tag` 版本序自动生成变更日志，Release 名称为 `ZGit <tag>`，附件包含：

- Windows：`z-git-tools-setup-<tag>-amd64.exe`
- Linux：`.deb`、`.rpm`、`.tar.gz`
- macOS：`ZGit-macos-universal.zip`、`z-git-tools-<tag>.dmg`
- 应用内更新：`update-windows-amd64.json`、`update-linux-amd64.json`、`update-darwin-universal.json` 及对应的 `z-git-tools-<版本>-<target>.tar.gz` 签名归档

构建任务分别在 `windows-latest`（工作流用 choco 安装 NSIS）、`ubuntu-24.04`、`macos-latest` 上执行 `go tool mygo build`；除 macOS 为 ad-hoc 签名、未公证（首次打开需右键“打开”）外，签名的更新文件还需要仓库 Secret `MYGO_UPDATER_PRIVATE_KEY`（`mygo keygen` 生成的 `mygo-update.key` 内容，缺失时构建步骤会直接报错）：

```bash
gh secret set MYGO_UPDATER_PRIVATE_KEY -R psvmc/z-git-tools-mygo < mygo-update.key
```

## 项目结构

```
z-git-tools-mygo/
├── app/               # 应用主包（main package）
│   ├── main.go            # 应用入口：窗口、设置与标签页恢复
│   ├── view.go            # 根视图：标签栏、批量同步、主题与自动刷新
│   ├── workspace.go       # 工作区：工具栏、侧栏、文件状态、提交面板
│   ├── history.go         # 提交历史：筛选、分页、定位、滚动同步
│   ├── graph.go           # 提交图布局与连线绘制
│   ├── dialogs.go         # 各类弹窗：克隆、推送、远程、设置、分支/标签等
│   ├── styles.go          # 布局常量与颜色/样式令牌
│   ├── state.go           # 应用状态、标签页管理、刷新与主题
│   ├── backend.go         # 仓库打开/克隆/初始化、配置读写、错误处理
│   ├── actions.go         # Git 操作：暂存、提交、推送、分支、标签、日志等
│   ├── welcome.go         # 主页：最近仓库、快捷入口
│   ├── update.go          # 应用内更新：检查、跳过版本、下载安装与重启
│   └── version.go         # 版本号、窗口标题、作者信息
├── internal/
│   ├── git/           # Git 命令封装（status、log、branch、push、diff、ignore 等）
│   ├── config/        # 本地配置存储（config.json）
│   ├── models/        # 共享数据结构
│   ├── diag/          # 诊断日志（app.log）
│   ├── shell/         # 打开文件夹 / 编辑器 / 凭据管理器
│   └── subprocess/    # 跨平台隐藏子进程窗口
├── resources/
│   └── icon.png       # 应用图标（1024×1024，用于 exe、安装包、dmg、Linux 图标）
├── mygo.json          # mygo 打包配置：名称、标识、版本、图标、输出目录、更新公钥
├── CHANGELOG.md       # 更新日志（每个版本一个 “## <版本>” 小节，作为应用内更新说明）
└── .github/workflows/
    └── release-all.yml
```

## 配置与数据

本地配置保存在用户配置目录下的 `z-git-tools/config.json`：

| 平台 | 路径示例 |
|------|----------|
| Windows | `%APPDATA%\z-git-tools\config.json` |
| macOS | `~/Library/Application Support/z-git-tools/config.json` |
| Linux | `~/.config/z-git-tools/config.json` |

主要字段：`recentRepos`（最近仓库）、`openTabs` / `activeTab`（上次打开的标签页与激活仓库）、`theme`、`defaultEditor`、`autoRefreshIntervalSec`、`defaultMainBranch`、`skippedUpdateVersion`（已跳过的更新版本）。

诊断日志在同一目录的 `logs/app.log`（超过 4 MB 时轮转为 `app.log.1`），发布版无控制台时用于排查界面空白、命令失败等问题。

## 说明

- 所有 Git 操作通过调用系统安装的 `git` 完成，请确保 Git 已正确安装并可在终端中执行。
- 「待提交 / 未推送」检测包含工作区未提交更改，以及当前分支相对上游或远程的未推送提交。
- 本工具为 Git 工作流辅助客户端，不替代命令行 Git；复杂冲突解决等场景仍建议使用终端或 IDE。

## 作者

码客说 · https://www.psvmc.cn/

## 许可证

见仓库根目录许可证文件（如有）。
