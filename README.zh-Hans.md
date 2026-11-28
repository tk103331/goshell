# GoShell

[English](README.md) | **简体中文**

GoShell 是一个简单的终端图形客户端，使用 Go 编写，基于
[MyGo](https://github.com/egoist/mygo)。它在一个原生窗口中管理 SSH、
Docker 和 Kubernetes 主机，在主机下打开终端会话，并把这些主机保存在
侧栏中。

# 功能

- 支持 SSH、Docker、Kubernetes 主机。Kubernetes 支持 kubeconfig +
  Context，也支持服务器 + Token。
- 一个主机可以打开多个会话，会话作为子项显示在主机下面。
- `LOCAL` 与所有主机平铺显示，通过图标和颜色区分 SSH、Docker 和
  Kubernetes。点击主机展开 / 折叠会话，悬停时的 `+` 可在该主机上新建会话。
- 左侧边栏支持搜索主机和会话。
- 中间区域左右分栏：左边终端，右边是文件和网页的多 Tab 面板。双击文件会
  按类型打开：Markdown 渲染显示（可切换源码）、图片预览显示、其他文本在
  内置代码编辑器中打开（语法高亮、查找替换、可切换自动换行，并能保存回
  本地、SSH 服务器、容器或 Pod）；右键菜单也可用系统默认应用打开。
- Command+单击（其他平台 Control+单击）终端中的 URL，会在右侧面板用
  WebView 标签页打开，支持后退、前进、刷新和在系统浏览器中打开；
  页面内要求新窗口的链接（如 `target="_blank"`）也会在当前 WebView
  标签页中打开。Settings > General 可以选择终端 URL 使用内置 WebView
  还是系统浏览器。单击命令行输出的文件路径则在内置编辑器中打开该文件。
- 右侧边栏支持本地、SSH、Docker 和 Kubernetes 会话，可按终端当前目录
  自动跟随，并可新建文件 / 文件夹、重命名、删除和复制路径。
- 右侧边栏的 Git 视图分上下两栏：上方是变更文件列表，底部可填写信息并
  提交选中的变更（每项前有勾选框，可全选/取消，未跟踪文件右侧的 + 可加入
  跟踪）；下方是当前分支的提交记录。双击文件在差异视图中显示改动，
  单击选中提交、双击在中间面板显示提交信息与全部文件的 Diff；分支行可
  切换分支并支持搜索；提交记录与图谱可按提交信息、作者或哈希过滤（支持
  author: / msg: / hash:），图谱按钮显示带泳道、分支和标签的提交历史。
  本地、SSH、容器和 Pod 会话都可用。
- Docker 容器选择支持搜索、镜像、状态展示和点击连接。
- Kubernetes 选择框支持搜索命名空间、Pod、容器，并自动选择默认项。
- 快捷命令以 Chip 显示在终端下方，支持实时预览、图标选择和悬停删除角标。
- 支持六种颜色主题并提供效果预览，浅色 / 深色外观默认跟随系统。
- 设置对话框（Command+,）集中管理新会话目录、外观、语言、颜色主题、
  终端字体族 / 字号 / 字重 / 行高、选中即复制、浅色与深色外观各自的
  Ghostty 主题、侧栏和通知；修改立即生效。
- 支持 Ghostty 终端主题。
- 支持上一个 / 下一个会话（Command+Shift+[ 和 ]，或其他平台的
  Control+PageUp / PageDown），以及 Command+1 到 9 切换到对应位置的会话。
- 支持英文和简体中文。
- 支持 Windows、Linux、macOS，感谢 [MyGo](https://github.com/egoist/mygo)。
- 保存的密码、私钥口令和 Token 会加密存储。
- 首次启动时检测本地 Docker daemon，并自动添加配置。
- 支持 Program Status Protocol（OSC 7501）：会话行图标显示程序状态，
  悬停可查看消息。
- 根据程序上报的 `app` 和终端标题识别编码 Agent：Claude Code、Codex、
  Gemini、OpenCode、Copilot、Cursor、Aider、Cline、Qwen、Kimi、Amp、
  Goose、Droid 和 Kiro 会在侧栏显示图标，在终端标题栏显示名称。
- 会话需要你时发送通知：程序等待你处理、出错或完成时，如果你正在
  别的会话或应用在后台，GoShell 会弹出桌面通知，点击即可回到该会话。
  Command+J（其他平台为 Control+Shift+J）跳到下一个需要处理的会话，
  应用图标上显示数量。
- 支持 Program Resume Protocol（OSC 7577）：程序退出后可带着它指定的
  命令，从 File > Resume Programs… 恢复。
- 终端标题栏支持查找；检测到新版本时，左侧栏底部显示下载提醒。
- 支持从 GitHub Release 签名自动更新，并提供 Help > Check for Updates…

# 截图

### 主界面
![GoShell 主界面](screenshot/main.png)

### 深色主题
![GoShell 深色主题](screenshot/dark.png)

### 颜色主题
![GoShell 颜色主题](screenshot/color-theme.png)

### 新建会话
![GoShell 新建会话](screenshot/new-session.png)

### 新建快捷命令
![GoShell 新建快捷命令](screenshot/command.png)

### 程序状态
![GoShell 程序状态](screenshot/program-status.png)

### 查找
![GoShell 查找](screenshot/find.png)

### 文件边栏
![GoShell 文件边栏](screenshot/files.png)

### SSH 主机
![GoShell SSH](screenshot/ssh-conf.png)

### Docker 主机
![GoShell Docker](screenshot/docker-conf.png)

### Docker 容器
![GoShell Docker 容器](screenshot/docker-container.png)

### Kubernetes 主机
![GoShell Kubernetes](screenshot/k8s-conf.png)

### Kubernetes 容器
![GoShell Kubernetes 容器](screenshot/k8s-container.png)

# 主机与会话

左侧边栏保存的是主机，而不是终端：`LOCAL` 以及已保存的 SSH 服务器、
Docker daemon 和 Kubernetes 集群，全部平铺在同一列表中，通过图标和颜色区分。
主机下显示该主机的会话。点击主机可展开 / 折叠会话；悬停时显示的 `+`
用于在该主机上新建会话。

会话列表顶部的 `+` 会打开新建会话弹层：第一项固定为 `LOCAL`，
后面是各主机及其地址、已打开会话数量，最后是「新建主机」。
没有任何已保存主机时，点击 `+` 直接创建 `LOCAL` 会话。终端上方没有标签页：
终端自己的标题栏显示当前会话名称，对应主机在左侧高亮。

SSH 主机直接建立连接。Docker 和 Kubernetes 会先打开选择框：

- Docker：显示运行中的容器，可搜索，包含镜像、状态和状态点；点击容器即可连接。
- Kubernetes：默认选择 `default` 命名空间、第一个 Pod 和第一个容器，
  字段均可搜索和修改。

新建主机时先选择 SSH、Docker 或 Kubernetes 卡片，然后只显示对应类型需要的字段。

# 快捷命令

通过 File > New Command 在终端下方添加快捷命令。弹窗提供命令 Chip 的实时预览
和 16 个图标选择；命令包含名称、发送文本和「发送后自动回车」开关。

点击命令 Chip 会发送到当前终端。鼠标移入 Chip 时，右上角显示红色删除角标；
右键可编辑或删除。

# 文件边栏

右侧边栏显示当前终端所在目录。它支持本机磁盘、SSH 服务器（SFTP）、
Docker 容器和 Kubernetes Pod 中的目录。点击文件夹进入，使用向上箭头返回，
或点击刷新重新读取；拖动边缘可调整宽度，双击边缘恢复默认宽度。

“Follow” 会让文件边栏跟随 shell 当前目录。shell 上报 OSC 7 时直接使用该目录；
在 Linux 上的 Docker、Kubernetes 和 SSH 中，会读取交互 shell 的 `/proc`
信息，因此无需 shell 配置也能跟随 `cd`。关闭 Follow 后，边栏停留在手动浏览的位置。
该选择会保存到下次启动。如果 zsh 没有上报目录，可以添加：

```sh
precmd() { printf '\e]7;file://%s%s\e\\' "$HOST" "$PWD" }
```

# 程序状态

GoShell 支持 [Program Status Protocol](https://www.superlogical.com/rex/docs/build/program-status)
（OSC 7501）。程序可以上报 `idle`、`working`、`done`、`blocked`、`error`
状态，并可附带 `app`、base64 编码的 `title` 和 `msg`、`progress` 百分比，
以及 `blocked` 时的 `kind`（`permission`、`question`、`auth`）。
带 `id` 的上报可以同时维护多条记录，`clear` 会删除指定记录及其子记录。

会话行显示 spinner、警示、勾选或叉号；主机显示其会话中最重要的状态。
悬停状态图标可查看程序、消息和进度。在终端中输入会清除 `done` 和 `error`
记录；新的 shell 提示符会清除 `working` 和 `blocked` 记录。
支持特性探测（`OSC 7501;?`）。

一个用于上报命令状态的 shell 函数示例：

```sh
status() {
  printf '\e]7501;state=%s:msg=%s\e\\' "$1" "$(printf '%s' "$2" | base64 | tr -d '\n')"
}

status working "Syncing photos"
rsync -a ~/Photos backup:/photos && status done "Photos synced" || status error "rsync failed"
```

# Agent

如果 GoShell 认识会话中运行的编码 Agent，就会给会话加上标记：来源可以是
Program Status 上报中的 `app`、终端标题开头的名称（例如 `✳ Claude Code`），
或者本地会话以 Agent 自己的命令启动时（例如恢复的程序）该命令名。侧栏
会话行显示 Agent 的图标（来自 [Simple Icons](https://simpleicons.org)，
没有图标时显示字母标记），状态以图标上的小圆点表示，终端标题栏显示
Agent 名称，相关通知也会带上 Agent 名称。

目前识别 Claude Code、Codex、Gemini、OpenCode、Copilot、Cursor、Aider、
Cline、Qwen、Kimi、Amp、Goose、Droid 和 Kiro。

# 需要你处理的会话

当程序处于 `blocked`、`error` 或 `done` 状态时，这个会话就需要你处理：
会话行会在名称下方显示程序的消息，主机行显示同样的标记，侧栏搜索框
旁边显示数量，应用图标上也会带上这个数量。

如果你正在查看别的会话，或应用在后台，GoShell 会弹出桌面通知，显示
程序的消息；点击通知会把窗口带到前台并切换到该会话。Command+J
（Windows 和 Linux 上为 Control+Shift+J）跳到下一个需要处理的会话，
优先跳到 `blocked` 的会话；没有这样的会话时会提示你。在终端中输入会
清除 `done` 和 `error` 记录，与协议一致。

# 程序恢复

GoShell 支持 [Program Resume Protocol](https://www.superlogical.com/rex/docs/build/program-resume)
（OSC 7577）。本地终端会把 `OSC7577_TOKEN` 放进伪终端首个进程的环境变量，
发现它的程序可以上报恢复所需的命令和工作目录。每条上报的哈希会用该 Token
校验，时间会与应用时钟比对，通过校验的记录保存在应用的数据目录中，只有
当前用户可读。SSH、Docker 或 Pod 中的会话不会获得 Token，因此远程程序无法
登记命令。

程序进程退出后，File > Resume Programs… 会列出它及其上报的命令：点击按钮
会在新标签页中按它指定的目录恢复一个程序，Resume All 则恢复全部。记录会在
应用重启后保留，因此程序能在重启后恢复；但用户主动关闭其标签页时记录会被
丢弃。若程序希望再次被恢复，它会重新上报。

# 外观与设置

通过 File > Settings…（Command+,）或主机侧栏底部的齿轮按钮打开设置对话框。
设置分为五页：

- 通用：新建本地会话时从用户主目录开始，还是从当前本地会话所在目录开始；
  以及终端 URL 使用内置 Web 标签页还是系统浏览器打开。
- 外观：跟随系统 / 浅色 / 深色外观、语言，以及六种颜色主题；每个主题
  都会按当前外观显示预览。
- 终端：终端字体族、字号、字重、行高、选中即复制，以及浅色外观和深色
  外观各自的 Ghostty 主题；选择“默认”则使用窗口自身的配色，并有实时预览。
- 侧栏：是否显示主机侧栏和文件侧栏，以及文件侧栏是否跟随 shell 目录。
- 通知：哪些状态需要通知、是否播放提示音、应用图标是否显示数量、
  是否弹跳图标。

所有修改都会立即应用到已打开的终端和窗口，并保存到下次启动。主机侧栏
底部保留调色板、月亮 / 太阳和 `中文`/`EN` 按钮作为快捷入口：调色板打开
“外观”页，另外两个仍然直接切换外观或语言。View 菜单提供相同的选项，
“System” 表示跟随系统外观和语言；View > Terminal Theme… 打开“终端”页。

终端标题栏包含左右栏切换、会话名与查找，可用更新提醒位于左侧栏底部；
新建快捷命令位于 File 菜单中。

# 本地 Docker

启动时 GoShell 会检查 `DOCKER_HOST`，或 Docker 客户端默认的 socket / pipe。
如果本地 Docker daemon 有响应，且还没有对应配置，会自动添加一个
“本地 Docker” 主机，只添加一次。用户删除后不会再次自动添加。

# 版本更新

打包后的应用会在后台检查 [GitHub 最新 Release](https://github.com/tk103331/goshell/releases)，
也可以从 Help > Check for Updates… 立即检查。原生更新窗口会显示版本和更新说明，
下载并校验签名后安装，并询问是否重启进入新版本。Help > About 显示当前版本；
检查到新版本时，左侧栏底部也会显示下载提醒。

更新文件使用 Ed25519 私钥签名，公钥保存在 `mygo.json` 的 `updates.publicKey`。
`mygo build` 从 `MYGO_UPDATER_PRIVATE_KEY` 读取私钥；发布工作流从同名
Repository Secret 读取：

```sh
gh secret set MYGO_UPDATER_PRIVATE_KEY < ~/Library/Application\ Support/mygo/update-keys/mygo-update.key
```

没有配置 Secret 时，Release 仍会构建，但不会包含更新清单，已安装的应用不会自动更新。
开发构建和通过包管理器安装的应用不支持自更新。

# 构建

MyGo 需要 Go 1.27.3+。终端由 Ghostty 的 libghostty-vt 模拟，`go run`
首次运行时会下载到用户缓存。

- Linux / macOS

``` shell
    git clone https://github.com/tk103331/goshell.git
    cd goshell
    go build
    sudo ./goshell
```

- Windows（需要以管理员身份运行）

``` shell
    git clone https://github.com/tk103331/goshell.git
    cd goshell
    go build
    goshell
```

# 语言

应用支持英文和简体中文（`locales/en.json`、`locales/zh-Hans.json`，
由生成的 `locales/catalog_gen.go` 提供）。可以通过主机侧栏底部的语言按钮
或 View > Language 切换；“System” 跟随用户语言，选择会保存到下次启动。

# 发布

提交代码、打上 `mygo.json` 中的版本标签并推送：发布工作流会构建 macOS
磁盘镜像、Windows 安装包和 Linux 安装包，上传到草稿 Release，然后发布。

``` shell
    jq -r .version mygo.json          # 0.1.0
    git tag v0.1.0
    git push origin v0.1.0
```
