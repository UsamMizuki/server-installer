<div align="center">

<img src="docs/illustrations/mahoyo-mansion.png" alt="冬夜洋馆里，青子拿来任务清单，有珠捧着茶杯安静地听她说话" width="960" />

# Server Installer

**选择模板，上传附件，在多台 Linux 服务器上运行你的 Shell 脚本。**

[![Build](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml/badge.svg)](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml)
![Go](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Desktop](https://img.shields.io/badge/Desktop-Fyne-526A9B)
![Platforms](https://img.shields.io/badge/Platforms-Windows%20%7C%20Ubuntu-7ABFB4)

[下载正式版](https://github.com/UsamMizuki/server-installer/releases/latest) · [快速开始](#快速开始) · [界面与主题](#界面与主题) · [从源码构建](#从源码构建)

</div>

Server Installer 是一个 Go + Fyne 单体桌面应用，通过 SSH / SFTP 在多台 Linux 服务器上运行你自己的 `.sh` 脚本。中文界面、可复用模板、并发执行、摘要校验和完整日志，都放在一个桌面窗口里。

不需要额外部署 Web 服务端或常驻 Agent；安装步骤、文件解压、服务启动和清理策略由脚本控制。

<table>
<tr>
<td width="50%"><img src="docs/illustrations/mahoyo-aoko-snow.png" alt="夕照与雪中的青子，抱着夹有 Server Installer 书签的记录册" width="460" /></td>
<td width="50%"><img src="docs/illustrations/mahoyo-alice-tea.png" alt="午后，有珠在洋馆沙发上翻书，纸兔停在书页边" width="460" /></td>
</tr>
</table>

## 可以做什么

| 功能 | 说明 |
| --- | --- |
| 安装模板 | 保存、编辑、重命名和复用认证、脚本、附件及执行参数；主页直接选择模板执行 |
| 自定义安装 | 每行输入一个 IP 或 IP:PORT，支持 IPv6、重复目标检查及单机认证覆盖 |
| SSH 认证 | 密码或私钥认证，支持带口令的私钥、连接测试、主机密钥变更检查 |
| 独立脚本 | `.sh` 直接上传到登录用户主目录，并在那里使用 `bash` 执行；无需附件 |
| 可选附件 | 多个任意文件，独立指定上传目录，不存在时创建；逐文件显示 MB 和百分比 |
| SHA256 | 本地上传过程中计算摘要，远端执行 `sha256sum`，只返回摘要，不下载文件回读 |
| 并发调度 | 默认 5 台，可配置上限；单机失败不影响其他目标，支持整批/单机取消和失败重试 |
| 实时输出 | 按机器查看 stdout / stderr、状态、耗时及退出码，使用等宽终端式显示 |
| Check | 对当前批次机器运行自定义命令；命令可在设置保存，执行输出仅临时显示 |
| 执行记录 | SQLite 保存结果及完整输出，支持日期/结果筛选、累计成功统计、删除和 CSV 导出 |
| 界面主题 | 默认主题与 Cyberpunk 2077；支持注册新主题，资源按需加载并共享复用 |

## 快速开始

### 获取程序

打开 [Releases → 最新版本](https://github.com/UsamMizuki/server-installer/releases/latest)，在 **Assets** 下载所需平台的安装包；不要选择 GitHub 自动生成的 Source code 源码压缩包。私有仓库需要登录有权限的 GitHub 账号。

开发版也可从 [Actions → Build desktop apps](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml) 的成功运行中，在 **Artifacts** 下载。

| 平台 | 构建产物 | 启动方式 |
| --- | --- | --- |
| Windows x64 | `ServerInstaller-windows-amd64.zip` | 解压后双击 `ServerInstaller.exe` |
| Ubuntu x64 | `ServerInstaller-ubuntu-amd64.tar.gz` | 解压后运行 `./ServerInstaller` |

程序运行不需要 Go、GCC 或数据库服务。请解压到可写目录；本地数据保存在可执行文件旁的 `data/`，更新程序时保留该目录。

Ubuntu 构建基于 22.04，需要图形桌面和系统 OpenGL / X11 库，不是无界面的服务端程序。可在 Ubuntu 桌面安装以下运行依赖：

```bash
sudo apt-get update
sudo apt-get install -y libgl1 libx11-6 libxcursor1 libxrandr2 libxinerama1 libxi6 libxxf86vm1 libxkbcommon0 libwayland-client0 fonts-noto-cjk fonts-dejavu-core
tar -xzf ServerInstaller-ubuntu-amd64.tar.gz
./ServerInstaller
```

### 执行一次安装

<img src="docs/illustrations/mahoyo-comic-start.png" alt="洋馆小剧场：青子准备一口气开始，有珠拉住她，提醒先确认目标地址" width="960" />

| 01 · 准备 | 02 · 核对 | 03 · 执行 | 04 · 收尾 |
| --- | --- | --- | --- |
| 选择模板或自己的脚本 | 确认目标、认证与附件 | 按设定并发运行，查看输出 | 检查退出码，保存或导出记录 |

1. 从主页选择已创建的模板，或打开「自定义安装」。模板通过独立的「创建模板」菜单管理。
2. 输入任务名称和目标，每行一个，例如 `192.168.1.10`、`192.168.1.11:2222`、`[::1]:2222`。
3. 填写 SSH 用户名和密码，或选择私钥；个别服务器可以单独覆盖认证。
4. 选择 `.sh` 脚本。按需添加附件并指定附件目录，附件可以为空。
5. 设置并发数、连接/执行超时及 SHA256 校验，点击开始。
6. 在「执行进度」选择机器查看实时输出；结束后在「执行记录」查看完整日志或导出 CSV。

## 脚本与附件如何落地

脚本默认上传到 SSH 登录用户的 `$HOME` 并在其中执行。可在自定义安装或模板中填写“脚本运行目录”：绝对路径直接使用，相对路径以 `$HOME` 为基准，不存在时自动创建（需有写入权限）。留空或使用旧模板时仍使用 `$HOME`。程序不创建远程临时工作目录，不安装常驻 Agent，不自动删除脚本或附件。同名普通文件会被覆盖；符号链接、目录等非普通目标会拒绝覆盖。

附件目录为空时使用 `$HOME`；相对路径相对于 `$HOME`；绝对路径按原路径使用。仅在有附件时创建指定目录。附件放在其他目录时，请在脚本中使用对应路径。

示例：用户名 `root`，脚本 `install.sh`，附件目录 `/opt/packages`：

```text
远程服务器
├── /root/install.sh         ← bash 执行，工作目录 /root
└── /opt/packages/
    ├── app.tar.gz           ← 可选附件
    └── app.conf
```

远端需要启用 SSH / SFTP，并有 `bash`；开启校验时还需要 `sha256sum`。登录用户必须有上传目录写入权限及脚本所需权限。脚本建议使用 **UTF-8 / LF**。可参考 [example.sh](assets/example.sh)。

取消任务会关闭 SSH 会话；已执行的操作不会回滚。脚本启动的后台进程应由脚本自行管理。服务器上的 SSH 审计等系统日志仍按服务器自身配置产生。

## 工作原理

SSH 连接成功后，Worker Pool 为每台机器分别上传文件、按需校验摘要，再使用 bash 执行脚本。状态和输出持续回传到桌面界面，安装结果及完整日志保存在本机 SQLite。

实时预览只读取选中机器的有限日志尾部，完整日志增量写入本地中转文件，批次结束后分块保存到 SQLite。历史完整日志分页读取，避免大量输出导致界面反复重建或大字符串复制。

输出支持中英文终端列宽、Tab、回车覆盖、退格及常见 ANSI 控制码清理；这里是日志查看器，不是完整的交互式终端。

### 文件一致，结果可查

<img src="docs/illustrations/mahoyo-comic-check.png" alt="洋馆小剧场：青子觉得文件看着一样，有珠拿出 SHA256 核对摘要" width="960" />

- **上传时核对文件。** 本地在上传过程中计算 SHA256，远端运行 `sha256sum` 返回摘要，再比较两端结果。
- **执行时观察状态。** 各台机器分别记录输出、耗时和退出码；单机失败不阻塞其他目标。
- **结束后留下记录。** 安装结果及完整日志存入 SQLite，可按条件查找或导出 CSV；Check 输出仅临时显示。

<img src="docs/illustrations/mahoyo-comic-retry.png" alt="洋馆小剧场：纸兔送出并行任务，有珠提醒青子只重试失败的目标" width="960" />

## 界面与主题

<img src="docs/illustrations/mahoyo-garden.png" alt="月下洋馆庭院，青子与有珠看着带回任务纸签的小纸兔" width="960" />

外观可以换，任务流程保持一致。默认主题支持明暗切换，Cyberpunk 2077 使用固定暗色；切换主题保留已打开的页面和弹窗，不中断安装或 Check 任务。

主题注册表统一管理配色、字体、图标、纹理和样式能力。新增常规主题只需增加定义与资源，设置页会自动发现。资源在选择主题时按需准备，字体解析继续使用共享缓存；当前没有启用完整卸载旧主题资源的实验方案。

扩展方式与失败回退见 [通用主题框架说明](docs/THEME_FRAMEWORK.md)。

## 本地数据与字体

| 路径 | 用途 |
| --- | --- |
| `data/check_commands.json` | Check 命令定义；不记录 Check 的执行输出 |
| `data/installer.db` | 安装模板、安装计划、安装历史和完整执行日志 |
| `data/known_hosts` | 首次连接自动信任并保存的 SSH 主机密钥，之后变更会拒绝连接 |
| `data/session-logs/` | 运行期间完整输出中转，成功保存历史后删除；保存失败时保留 |
| `data/application.log` | 程序运行日志 |

首次升级时，程序从旧的 `data/history.db` 复制已有数据库内容，并导入 `data/templates.json` 中的安装模板。之后使用 `data/installer.db`。

「当前安装计划」按本地日期展示本期各模板的目标、已安装和剩余台数。「历史安装计划」顶部列出本期计划，也可以查看往期和未开始的计划，并按计划或模板名称搜索、新建、编辑或删除计划。每个计划可为多个安装模板分别设置目标台数。

安装计划按服务器的安装完成时间统计。每个模板在计划日期内成功安装的服务器地址计一次，旧版未关联模板的执行记录仍可在「执行记录」中查看。

模板保存在本机，不复制脚本或附件内容，也不保存服务器目标列表；移动源文件后需要更新模板路径。按当前产品配置，模板密码和私钥口令会以明文保存在本地数据库中；执行历史不专门保存认证字段，输出中的已知认证口令会脱敏。

可将自行持有授权的苹方字体放在程序旁的 `fonts/PingFang.ttc` 或 `fonts/PingFang.ttf`，重启生效。未提供时，Windows 回退到系统微软雅黑，Ubuntu 使用系统 Noto Sans CJK；终端区域使用系统等宽字体。仓库与 CI 不分发苹方或 Windows 系统字体。

## 从源码构建

需要 `go.mod` 指定的 **Go 1.26.5**。Fyne 的原生图形驱动需要 CGO 和 C 编译器；SQLite 使用 modernc 的纯 Go 驱动。

### Windows

安装 Go 和 MinGW-w64 GCC，将 `gcc`、`windres` 加入 PATH。也可以将工具链放在 `.build/toolchain/mingw64/bin/`。

```powershell
git clone https://github.com/UsamMizuki/server-installer.git
cd server-installer
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

脚本运行测试、嵌入图标并生成 `dist/ServerInstaller.exe` 和 SHA256 文件。构建缓存和临时文件统一放在 `.build/`。

### Ubuntu

```bash
sudo apt-get update
sudo apt-get install -y gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev xvfb fonts-noto-cjk fonts-dejavu-core
git clone https://github.com/UsamMizuki/server-installer.git
cd server-installer
bash build.sh
./dist/ServerInstaller
```

`build.sh` 运行测试并生成本机 Linux 可执行文件。无 DISPLAY 且安装了 Xvfb 时，自动在虚拟显示器中运行测试。

### GitHub Actions

[build.yml](.github/workflows/build.yml) 仅支持手动触发。打开仓库 **Actions → Build desktop apps → Run workflow**，选择分支后确认，即可同时构建 Windows 和 Ubuntu。推送代码、推送标签和 Pull Request 不会自动构建。

- **Windows x64**：Windows 2022 Runner + MinGW，测试后生成带图标的 GUI EXE 和 ZIP。
- **Ubuntu x64**：Ubuntu 22.04 Runner，安装图形依赖，在 Xvfb 下测试并生成 tar.gz，保留可执行权限。
- 两个平台都附带 README、示例脚本和 SHA256，产物保留 30 天。进入 Actions 的成功运行即可下载；当前流程不自动创建 Release。

### 测试

```bash
go test -tags ci ./...
go test -race ./internal/...
```

`ci` 标签用于软件图形驱动测试，不能代替原生可执行文件构建。SSH 集成测试启动真实本地 TCP SSH/SFTP 服务并调用本机 bash，覆盖上传、校验、退出码、取消和超时；调度单元测试使用可控测试执行器。测试数据不会写入实际安装历史。Windows 上相应集成测试需要 Git Bash。

## 代码结构

```text
server-installer/
├── main.go                  # 桌面入口
├── ui/                      # 页面、主题、输出显示及平台适配
│   └── themes/              # 主题定义契约、注册表和共享资源
├── internal/
│   ├── connection/          # SSH 认证与主机密钥
│   ├── transfer/            # SFTP 与远端摘要校验
│   ├── execution/           # Shell 会话与退出码
│   ├── task/                # 调度、状态、取消与重试
│   ├── templates/           # 安装模板
│   ├── check/               # 临时命令执行
│   ├── history/             # SQLite、统计与 CSV
│   ├── logstore/            # 日志中转和有限内存预览
│   ├── terminal/            # 输出格式处理
│   └── config/              # 配置与目标解析
├── assets/                  # 图标、字体说明、示例脚本
├── docs/                    # README 图示
├── .github/workflows/       # Windows / Ubuntu 自动构建
├── build.ps1
└── build.sh
```

连接、上传、执行和调度相互独立。新任务类型可以实现 `task.Executor`；连接层预留可替换 Dialer，日志使用标准库 `slog`。界面后台更新通过 `fyne.Do` 回到 Fyne 主线程。

依赖环境参考：[Fyne 开发环境](https://docs.fyne.io/started/quick/) · [Fyne 后台线程更新](https://docs.fyne.io/started/goroutines/) · [GitHub Go 构建文档](https://docs.github.com/en/actions/tutorials/build-and-test-code/go)。

## 关于这些插图

<img src="docs/illustrations/mahoyo-comic-finish.png" alt="洋馆小剧场：任务完成，有珠收好执行记录，两人终于可以安心喝茶" width="960" />

八张 AI 同人插画以《魔法使いの夜／魔法使之夜》的苍崎青子与久远寺有珠为主角，形象与氛围参考 [原作 CG 图集](https://www.ymgal.games/co/picset/218554194414534656) 及 [TYPE-MOON 官方角色介绍](https://typemoon.com/products/mahoyo/character/)。角色归 TYPE-MOON 所有；图集原图只用于绘制参考，未随项目分发。

洋馆、茶与纸兔之间的四则小剧场是本项目创作的轻松番外，用魔术记录册引入 Server Installer 的目标确认、摘要校验、失败重试和执行记录；不属于原作剧情，也不是程序界面截图。插图使用内置 image_gen 重绘，绘制说明和完整提示词见 [插图记录](docs/illustrations/README.md)。
