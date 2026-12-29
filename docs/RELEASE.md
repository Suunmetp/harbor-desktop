# Windows 验证与 GitHub 发布

## 维护者检查

使用 Windows x64、PowerShell 7 和 Go。首次构建需访问 Go 模块代理与 GitHub Releases。固定版本 frp 压缩包可预放在 `.local/tools/frp_0.61.1_windows_amd64.zip`；构建脚本验证 SHA-256 后才会解压。不要关闭模块校验。

```powershell
./scripts/build.ps1
./scripts/smoke.ps1
$env:HARBOR_TEST_FRPS = (Resolve-Path .local/tools/frp_0.61.1_windows_amd64/frps.exe).Path
go test -count=1 -v ./...
```

桌面冒烟测试要求 WebView2 和可交互桌面，测试前先退出其他 Harbor 实例。回环 FRP 测试只使用临时配置和动态端口。未配置 HARBOR_TEST_FRPS 时跳过该项。若使用本机 frpc 路径构建，需另行指定可信的 frps。

可选浏览器测试需要 Node.js、playwright-core 和本机 Chromium。例子在忽略目录中安装测试依赖：

```powershell
npm install --prefix .local/test --no-save playwright-core@1.62.1
$env:NODE_PATH = (Resolve-Path .local/test/node_modules).Path
$env:CHROME_PATH = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
node scripts/ui-test.cjs .local/screens
node scripts/integration.cjs
./scripts/package.ps1
```

如果使用其他 Chromium 可执行文件，请替换 CHROME_PATH。集成测试占用本机 28975、7866 和 7867，请先确保端口空闲。仅向本机模拟服务发出生图请求。测试输出和缓存不发布。

## 发布至 GitHub

建议仓库名 `harbor-desktop`，描述：**栖港 · Go 编写的 Windows 局域网工具箱，集成 TCP 转发、FRP、文件传输、生图画廊和本机 API 管理。**

1. 创建空仓库，不要预先创建 README、许可证或 .gitignore。确认公开范围、许可和二进制分发要求。
2. 在仓库根目录运行以下命令，把示例组织名换成你的 GitHub 账号或组织：

```powershell
git remote add origin https://github.com/YOUR-ACCOUNT/harbor-desktop.git
git push -u origin main
git push origin v2.0.0
```

3. 工作流在 main、PR 和手动触发时构建 Windows 版本。推送版本标签时还会创建 **Release 草稿**，需允许 Actions 创建发布。检查构建日志、文件名、校验值和版本说明后再手动发布。后续版本同步更新资源、UI、脚本默认版本和变更记录。
4. 若手工发布，上传同一次构建的 `Harbor.exe`、`Harbor-2.0.0-windows-amd64.zip` 和 `SHA256SUMS.txt`。源码可使用 GitHub 的标签归档。切勿把工作目录直接压缩上传；源码请使用 `git archive`。

本地 zip 包与 Actions 重新构建的 zip 可能因压缩器或时间戳不同而具有不同哈希，请勿混用校验文件。
