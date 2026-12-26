# Windows 沙箱验证

这里有两套验证方式：

## 1. GitHub Actions（推荐，自动）

`.github/workflows/verify-windows.yml` 会在 `windows-latest` 上：

1. 运行 `go test ./...`
2. 编译 `RootlessTune.exe` 和假 `adb.exe`
3. 运行 `win-sandbox/oem/verify.ps1`：启动 GUI，用 UI Automation 点击「一键优化」和「还原上次优化」，
   并用假 adb 状态文件断言卸载/停用/设置/还原结果，同时截图
4. 上传 `verify-output/`（截图、`verify.log`、`adb.log`、`state-*.json`、`verify-summary.txt`）

手动触发：仓库 Actions 页面选择 `verify-windows-gui` → Run workflow。

## 2. 本机 KVM + dockur/windows

需要 Linux 上可用的 `/dev/kvm` 与 Docker：

```bash
mkdir -p win-sandbox/storage win-sandbox/shared/verify-output
# oem 目录需要包含 RootlessTune.exe、假 adb.exe、install.bat、verify.ps1
docker run -d --name win-sandbox --stop-timeout 120 \
  -e VERSION=10 -e RAM_SIZE=4G -e CPU_CORES=3 \
  -p 8006:8006 -p 3389:3389 \
  --device=/dev/kvm --device=/dev/net/tun --cap-add NET_ADMIN \
  -v "$PWD/win-sandbox/storage:/storage" \
  -v "$PWD/win-sandbox/oem:/oem" \
  -v "$PWD/win-sandbox/shared:/shared" \
  dockurr/windows:latest
```

Windows 首次自动安装完成后会在登录时执行 `C:\OEM\install.bat`，进而运行 `verify.ps1`，
结果写入共享目录的 `verify-output/`。浏览器打开 `http://127.0.0.1:8006` 可查看虚拟机画面。

> 注：本机实测从 Microsoft 下载 Windows 10 中文版链接被拦截、英文版 ISO 带宽约 0.4 MB/s/连接，
> 因此默认验证以 GitHub Actions 的 Windows runner 为准；本机 KVM 方式作为备用。

## 最近一次验证结果

GitHub Actions `verify-windows-gui`（windows-latest，Windows Server 2025 桌面会话）：

- `RESULT: PASS`，`FAILURES: 0`
- 覆盖：窗口启动、设备检测、清单预览、一键优化确认、卸载/停用降级、设置核验、缓存/ART（ART 默认不勾选，勾选后可执行）、一键还原、
  保护包与用户 App 不被修改
- 截图与日志归档在仓库 `docs/verification/` 目录

## adb 自动下载验证

`verify-adb-download.ps1` 会在一台没有 adb 的 Windows 环境中启动程序（清空 PATH 与缓存目录）：

1. 断言弹出「需要 ADB」对话框
2. 自动点击 Yes，从 Google 官方下载 platform-tools 到 `%LOCALAPPDATA%\RootlessTune\platform-tools`
3. 断言 `adb.exe`、`AdbWinApi.dll`、`AdbWinUsbApi.dll` 已解压，且 `adb.exe version` 可运行
4. 断言主界面显示「adb 已就绪」后进入设备检测（无手机时提示未检测到设备）

最近一次结果：`RESULT: PASS / FAILURES: 0`，日志见 `docs/verification/verify-adb.log`，
截图见 `08_adb_prompt.png`、`09_adb_downloaded.png`。
