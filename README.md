# 栖港 · Harbor

**一个 Windows 桌面工具，集中管理局域网转发、FRP、文件共享、生图画廊和本机 API。**

[![Windows x64](https://img.shields.io/badge/Windows-x64-087ff4)](#快速开始)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00add8)](#从源码构建)
[![License: MIT](https://img.shields.io/badge/license-MIT-20996c)](LICENSE)

[快速开始](#快速开始) · [从 1.3 迁移](docs/MIGRATION.md) · [服务端指南](docs/frps-guide.html) · [构建与发布](docs/RELEASE.md) · [变更记录](CHANGELOG.md)

![栖港的局域网转发界面，默认仅监听本机](docs/desktop.png)

## 快速开始

1. 在仓库的 **Releases** 中选择 Windows x64 版。下载 `Harbor.exe` 即可运行；需要离线指南和许可文本时，下载 `Harbor-2.0.0-windows-amd64.zip` 并解压。
2. 在 PowerShell 中执行 `Get-FileHash .\Harbor.exe -Algorithm SHA256`，与同一版本的 `SHA256SUMS.txt` 核对。此版本未进行 Windows 代码签名。
3. 使用 Windows 10/11 x64，确保已安装 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。双击程序，无需安装 Go、Node.js 或 .NET SDK。
4. 首次运行不启动共享或穿透。选择一项服务，检查地址和权限，再点击启动。已有服务运行时默认关闭窗口会收起到托盘；彻底退出请使用 **偏好设置 → 退出并停止服务**。

### 例子：让同网段的手机访问电脑上的网站

假设电脑上的网站已在 `127.0.0.1:8080` 运行。打开「局域网转发」，将入口 IP 选为当前电脑的私有网卡地址，入口端口填 `8081`，目标保持 `127.0.0.1:8080`。需要限制访问时，把手机的 IPv4 地址填入白名单。启动后在手机浏览器中打开 `http://电脑的入口IP:8081/`。测试完毕点击「停止转发」。

> 只共享你有权发布的服务。不要转发管理后台、数据库、远程桌面或未设访问控制的内部接口。文件传输采用 HTTP，同一私有子网的设备不需要密码即可下载所选目录中的文件。

## 功能

| 模块 | 能做什么 | 需要准备 |
| --- | --- | --- |
| 局域网转发 | TCP 并发转发、网卡选择、单 IP 白名单、连接统计 | 本机已有的 TCP 服务 |
| FRP 穿透 | 单条 HTTP 代理、多域名、TOML 导入导出、保存前校验、恢复上一版、可选登录启动 | 自己的 frps 服务器、域名和认证信息 |
| 文件传输 | 文件和文件夹上传、8 MiB 分块续传、Range 下载、ZIP 批量下载、接收助手 | 专用共享目录；默认只允许访客下载 |
| GPT 生图 | 画廊、文生图、参考图编辑、访客访问码、主机加密保存接口配置 | 可用的兼容接口、模型和 API Key，实际调用可能收费 |
| 本机 API | 检查端口、保存启动参数、启动已有 ChatGPT2API 项目、打开管理页面 | 自备可信项目目录及运行环境，栖港不附带后端、账号或会话 |

<details>
<summary>查看 FRP 穿透界面</summary>

![FRP 服务器、代理与域名设置](docs/frp.png)

截图由仓库内的桌面前端和测试数据生成，不含实际网络信息。离线部署指南可在应用的「FRP 穿透 → 服务端部署指南」中打开。
</details>

### 默认端口与数据

| 服务 | 端口 | 访问范围 |
| --- | --- | --- |
| 转发入口 → 目标 | 8081 → 8080 | 初始为本机，可选已连接的私有网卡 |
| 文件共享 | 8787 | 启用后向同一私有子网开放，本机地址用于管理 |
| 生图管理 / 画廊 | 7866 / 7867 | 管理仅本机，画廊默认仅本机，可选访客访问 |
| 外部 API / 管理页面 | 38650 / 38651 | 本机，端口可改 |
| FRP 服务端 | 7000 | 客户端出站连接，可改 |

配置和 WebView2 数据位于 `%LOCALAPPDATA%\HarborGo`。FRP 配置、运行快照、备份和导出的 TOML 均可能含**明文令牌**。不要把配置目录提交至 Git 或用作共享目录。有关数据边界、卸载和回退，请阅读 [迁移说明](docs/MIGRATION.md) 和 [安全说明](SECURITY.md)。

## 从源码构建

在 Windows x64 中使用 PowerShell 7、Go 1.26 或更高版本。项目使用 Go 模块；本地验证使用 Go 1.27.5。

```powershell
./scripts/build.ps1
./scripts/package.ps1
```

构建脚本下载固定版本的 frp 官方包并校验压缩包和客户端的 SHA-256，生成 Windows 图标和清单，运行模块检查、静态检查及测试，最后将文件写入 `release/`。已持有匹配的 frpc 时可使用 `./scripts/build.ps1 -FrpcPath 'D:\tools\frpc.exe'`。直接运行 `go build .` 不会准备 frpc 和资源。

```text
├── *_windows.go       桌面窗口、服务管理、托盘与本机配置
├── cmd/resources/     Windows 资源生成器
├── internal/
│   ├── bridge/        TCP 转发和访问范围
│   ├── profile/       FRP 配置解析与生成
│   ├── ferry/         文件共享、批量接收与断点续传
│   └── gallery/       生图网关、管理页和内嵌画廊
├── ui/                WebView2 桌面界面，无需前端构建工具
├── assets/            图标、字体、构建时嵌入的组件
├── scripts/           构建、测试与打包
└── docs/              迁移、发布和服务端部署文档
```

## 贡献与许可

**本程序不自带ChatGPT2API号池项目，参考佬二开的项目**:https://github.com/VisualLex/chatgpt2api-app

**GPT网页生图功能采用的是佬开发的项目**：https://github.com/CookSleep/gpt_image_playground

参见 [贡献指南](CONTRIBUTING.md)。原创代码使用 [MIT 许可证](LICENSE)。frpc、画廊、字体及其他依赖遵循各自许可，详见 [第三方声明](THIRD_PARTY_NOTICES.md)。本项目与其他同名软件没有隶属关系。
