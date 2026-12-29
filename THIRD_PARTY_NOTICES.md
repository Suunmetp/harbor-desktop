# Third-party notices

Harbor's MIT license covers original Harbor code only. Included components retain their own terms. The Windows app also exposes the notices through 偏好设置 → 第三方许可.

| Component | Use | Notice |
| --- | --- | --- |
| [fatedier/frp](https://github.com/fatedier/frp/tree/v0.61.1) | Unmodified Windows x64 frpc 0.61.1, compressed into release builds only | [Apache-2.0](licenses/frp.txt) |
| [CookSleep/gpt_image_playground](https://github.com/CookSleep/gpt_image_playground) | Browser gallery assets inherited from Harbor 1.3; local profile injected at runtime | [MIT](licenses/Playground-MIT.txt), [bundled dependencies](licenses/third-party-notices.txt) |
| Harbor UI | Renamed subset of Adobe Source Han Sans SC Bold 2.004 | [OFL-1.1](licenses/HarborUI-OFL.txt) |
| Gallery fonts and icons | Inherited attribution set | [HarmonyOS Sans](licenses/HarmonyOS-Sans-LICENSE.txt), [Maple Mono](licenses/MapleMono-LICENSE.txt), [Lobe Icons](licenses/LobeIcons-LICENSE.txt) |
| [go-webview2](https://github.com/jchv/go-webview2), [go-winloader](https://github.com/jchv/go-winloader) | Windows host and loader | [MIT](licenses/go-webview2.txt), [ISC](licenses/go-winloader.txt) |
| WebView2Loader | Microsoft SDK loader included with go-webview2; the browser runtime is not bundled | [Microsoft](licenses/WebView2Loader.txt) |
| [go-toml](https://github.com/pelletier/go-toml) | TOML parsing and serialization | [MIT](licenses/go-toml.txt) |
| [go-qrcode](https://github.com/skip2/go-qrcode) | Guest QR code | [MIT](licenses/go-qrcode.txt) |
| Go and x packages | Runtime, Windows integration, internationalized host names | [Go](licenses/Go.txt), [sys](licenses/x-sys.txt), [net](licenses/x-net.txt), [text](licenses/x-text.txt) |

The module versions and hashes are locked in [go.mod](go.mod) and [go.sum](go.sum). The resource generator uses [tc-hib/winres](https://github.com/tc-hib/winres) and its image-processing dependencies at build time only. Harbor does not bundle an API provider, account database, user credentials or operating-system runtime.
