<div align="center">

<img src="docs/hero.png" alt="樱花树下，小猫带着服务器一起工作" width="960" />

# Server Installer

**选择模板，上传附件，在多台 Linux 服务器上运行你的 Shell 脚本。**

[![Build](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml/badge.svg)](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml)
![Go](https://img.shields.io/badge/Go-1.26.5-00ADD8?logo=go&logoColor=white)
![Desktop](https://img.shields.io/badge/Desktop-Fyne-B83F69)
![Platforms](https://img.shields.io/badge/Platforms-Windows%20%7C%20Ubuntu-F8BBD0)

[下载构建](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml) · [快速开始](#快速开始) · [从源码构建](#从源码构建) · [工作原理](#工作原理)

</div>

Server Installer 是一个 Go + Fyne 单体桌面应用，提供中文界面与樱花粉主题。它通过 SSH / SFTP 完成临时批量安装，不需要部署 Web 服务端，也不维护长期服务器资产。安装步骤、文件解压、服务启动和清理策略由你自己的 `.sh` 脚本控制。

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

## 快速开始

### 获取程序

打开 [Actions → Build desktop apps](https://github.com/UsamMizuki/server-installer/actions/workflows/build.yml)，进入最近一次成功的运行，在 **Artifacts** 下载所需平台。私有仓库需要登录有权限的 GitHub 账号。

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

1. 从主页选择已创建的模板，或打开「自定义安装」。模板通过独立的「创建模板」菜单管理。
2. 输入任务名称和目标，每行一个，例如 `192.168.1.10`、`192.168.1.11:2222`、`[::1]:2222`。
3. 填写 SSH 用户名和密码，或选择私钥；个别服务器可以单独覆盖认证。
4. 选择 `.sh` 脚本。按需添加附件并指定附件目录，附件可以为空。
5. 设置并发数、连接/执行超时及 SHA256 校验，点击开始。
6. 在「执行进度」选择机器查看实时输出；结束后在「执行记录」查看完整日志或导出 CSV。

```mermaid
flowchart LR
    A[选择模板 / 自定义安装] --> B[输入本次目标和认证]
    B --> C[选择脚本与可选附件]
    C --> D[并发执行]
    D --> E[实时状态与输出]
    E --> F[SQLite 执行记录]
    E --> G[Check 自定义命令]
```

## 脚本与附件如何落地

脚本上传到 SSH 登录用户的 `$HOME`，工作目录也是 `$HOME`。程序不创建远程临时工作目录，不安装常驻 Agent，不自动删除脚本或附件。同名普通文件会被覆盖；符号链接、目录等非普通目标会拒绝覆盖。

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

<img src="docs/banner.svg" alt="Server Installer — Linux 脚本批量运行器" width="880" />

```mermaid
flowchart TB
    UI[Fyne 桌面界面] --> T[模板 / 任务配置]
    T --> M[Worker Pool · context 取消与超时]
    M --> W1[目标 A]
    M --> W2[目标 B]
    M --> W3[目标 N]
    W1 & W2 & W3 --> SSH[SSH 连接与认证]
    SSH --> SFTP[SFTP 上传脚本和附件]
    SFTP --> SHA[可选远端 SHA256 校验]
    SHA --> BASH[bash 执行 · stdout / stderr]
    BASH --> LOG[增量日志与状态快照]
    LOG --> VIEW[虚拟列表实时预览]
    LOG --> DB[(本地 SQLite 完整历史)]
```

实时预览只读取选中机器的有限日志尾部，完整日志增量写入本地中转文件，批次结束后分块保存到 SQLite。历史完整日志分页读取，避免大量输出导致界面反复重建或大字符串复制。

输出支持中英文终端列宽、Tab、回车覆盖、退格及常见 ANSI 控制码清理；这里是日志查看器，不是完整的交互式终端。

## 本地数据与字体

| 路径 | 用途 |
| --- | --- |
| `data/templates.json` | 安装模板，包括选择保存的认证密码/私钥口令及本地文件路径 |
| `data/check_commands.json` | Check 命令定义；不记录 Check 的执行输出 |
| `data/history.db` | 安装历史和完整执行日志 |
| `data/known_hosts` | 首次连接自动信任并保存的 SSH 主机密钥，之后变更会拒绝连接 |
| `data/session-logs/` | 运行期间完整输出中转，成功保存历史后删除；保存失败时保留 |
| `data/application.log` | 程序运行日志 |

模板保存在本机，不复制脚本或附件内容，也不保存服务器目标列表；移动源文件后需要更新模板路径。按当前产品配置，模板密码和私钥口令会以明文保存在本地 JSON 中；执行历史不专门保存认证字段，输出中的已知认证口令会脱敏。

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

[build.yml](.github/workflows/build.yml) 在推送 `main`、推送 `v*` 标签、Pull Request 或手动运行时构建：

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
