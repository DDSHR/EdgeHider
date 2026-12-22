## 选择下载包

- **macOS 13 及以上，Apple 芯片**。下载 `EdgeHider-v1.2.0-macOS-arm64.zip`，退出旧版后解压，将应用拖入“应用程序”，并在“隐私与安全性”中确认辅助功能授权。应用采用临时签名，未经 Apple 公证。
- **Windows 10 22H2 / 11，x64 预览版**。下载 `EdgeHider-v1.2.0-Windows-x64-preview.zip`，解压运行 EdgeHider.exe，点击托盘图标选择应用。程序未签名，日常桌面交互仍待实机验证。[使用说明](https://github.com/DDSHR/EdgeHider/blob/v1.2.0/Windows/README.md)

## 本次变化

两版都只在左、右、上三边触发隐藏，底边不再触发。左右下角仍可沿侧边隐藏。Mac 旧配置的底部方向会转为自动检测。

Windows 版使用系统最小化收起前台窗口，在原窗口对应的边缘悬停即可唤回。支持按应用设置方向、热区宽度和隐藏延时，关闭总开关或退出时恢复窗口。暂不提供 Mac 版的边条和滑动动画。

Mac 版在其他应用原生全屏中唤回窗口仍可能切换桌面，见 [Issue #1](https://github.com/DDSHR/EdgeHider/issues/1)。
