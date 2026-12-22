# EdgeHider v1.2.1 for Windows 预览版

面向 Windows 10 22H2 和 Windows 11 的 x64 桌面。免安装，无需另装 Go。原版预览包未签名。请通过 EdgeHider.exe 的属性查看数字签名，系统拦截时请保留安全防护。详见 [Code signing policy](https://github.com/DDSHR/EdgeHider#code-signing-policy)。

卸载时请先通过托盘恢复全部窗口并退出，再删除解压目录。要清除偏好设置，可删除 %APPDATA%\EdgeHider。

1. 解压后双击 EdgeHider.exe，在任务栏通知区域找到 EdgeHider，图标可能在向上箭头里。
2. 先打开一个普通窗口，例如记事本。点击托盘图标，在“选择应用”里勾选对应程序。默认不管理任何应用。
3. 拖动这个前台窗口到工作区左、右或上边缘 12 像素内，松手并移开鼠标。默认 500 毫秒后窗口滑到边缘外并留下应用图标。若系统显示贴靠布局，避免将窗口拖成最大化。
4. 在边缘图标上悬停约 0.2 秒即可唤回。进入窗口操作后移开鼠标，可再次收起。底边不触发。
5. 托盘可调整方向、热区和延时。可单独唤回、恢复全部、关闭总开关或退出。之前自行最小化的窗口不由 EdgeHider 恢复。

设置保存在 %APPDATA%\EdgeHider\settings.json，按程序完整路径区分。可在托盘设置露出边条，默认完全隐藏。窗口保持打开，若收起后会移入相邻显示器，则跳过该边。退出前请使用托盘菜单恢复窗口。异常终止后如窗口仍在屏幕外，可选中窗口后按 Alt+空格，再按 M 和方向键移回。前台应用覆盖整个显示器时暂停悬停唤回。管理员窗口、自绘无边框窗口及最小化到应用自身托盘的窗口可能不适用。

## 从源码构建

在 Windows 上安装 Go 1.22 或以上版本，进入 Windows 目录运行以下命令。原生测试会短暂创建普通测试窗口。

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o EdgeHider.exe .
```

签名构建使用 GitHub Windows 环境的 x64 MinGW windres 与 `./build.ps1` 写入产品名及版本。

跨平台测试覆盖三边判断、负坐标显示器、热区和延时。Windows 上会额外检查实际窗口滑到边缘外并留下应用图标和恢复。建议再手动验证多屏、锁屏、截屏以及关闭总开关时的行为。
