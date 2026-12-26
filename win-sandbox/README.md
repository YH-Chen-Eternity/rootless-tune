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
