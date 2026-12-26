# RootlessTune

免 Root 的安卓手机优化小工具（Windows 桌面版）。界面只有三件事：

1. **去除遥测**：卸载厂商预置的运营商自注册、系统遥测/日志上报组件，并关闭系统上报开关
2. **去除广告**：卸载系统广告/推广组件（如遇系统保护无法卸载，会自动改为停用）
3. **优化性能配置**：动画缩放调到 0.5、关闭后台 Wi-Fi 扫描、清理应用缓存、触发 ART 编译优化

支持 **一键还原**：每次优化前自动保存快照，包和设置都能恢复。

> 本工具**只处理内置清单中的系统组件和少量系统设置**，不提供按 App 优化、应用管理、ADB 控制台等功能，也不解锁 BL、不 Root、不刷机、不提供漏洞提权。

![icon](assets/app.png)

## 使用（Windows 10/11 64 位）

1. 手机打开「开发者选项 → USB 调试」，用数据线连接电脑；手机弹窗中点「允许」。
2. 运行 `RootlessTune-Windows-x64.exe`。
3. 首次若电脑没有 adb，程序会询问是否自动下载 Google 官方 platform-tools（约 8 MB，只保存在本机）。
4. 程序自动检测设备并显示预览：
   - 匹配到的遥测/广告组件（清单内且当前已安装的才会出现在“将处理”中）
   - 性能配置的固定项目
5. 点击「**一键优化**」，确认后等待完成。**建议约 15 秒后再重启手机**（给系统留出落盘时间，避免 `com.miui.analytics` 等组件复活）。
6. 如需回退，重新连接手机后点击「**还原上次优化**」。

勾选项默认全选，也可以只勾选其中一项单独执行。`ART 编译优化` 属于耗时任务（实测约 8 分钟），期间请保持手机连接，不要关闭程序。

## 当前内置清单

### 去除遥测

- **运营商自注册组件**：多厂商清单（跨厂商/OPPO 系/小米系/vivo/华为/荣耀/魅族/摩托罗拉/红魔），参考 [TelemetryCleaner](https://github.com/Eynnzerr/TelemetryCleaner) 的清单与真机验证状态（MIT 协议，见 `NOTICE`）。
  - 其中 vivo `com.vivo.devicereg` 等受系统保护的组件，纯 ADB 通常会被拦截；工具会尝试并在失败时提示需要手机端 TelemetryCleaner + Dhizuku 增强或 Root。
- **厂商系统遥测/日志组件**：当前内置小米/Redmi/POCO 的实测清单（`com.miui.analytics`、`com.miui.misightservice`、`com.xiaomi.security.onetrack` 等），均标注“已实测”。
- **系统上报开关**：`secure/upload_log_pref=0`、`global/send_action_app_error=0`。

### 去除广告

当前内置小米/Redmi/POCO 实测清单：`com.miui.systemAdSolution`、`com.miui.hybrid`、`com.mfashiongallery.emag`、`com.miui.newhome`。其他厂商的广告组件清单尚未收录，欢迎按下方指南贡献（工具只会处理当前厂商匹配且在手机上存在的清单项）。

### 优化性能配置

| 项目 | 操作 |
| --- | --- |
| 动画缩放 | `window_animation_scale` / `transition_animation_scale` / `animator_duration_scale` 设为 `0.5` |
| 后台 Wi-Fi 扫描 | `wifi_scan_always_enabled` 设为 `0` |
| 应用缓存 | `cmd package trim-caches`（只清缓存，不删聊天记录、登录态、游戏资源） |
| ART 编译优化 | `cmd package bg-dexopt-job`（耗时数分钟，期间手机微热属正常） |

不修改分辨率、息屏时间、温控/调度，也不限制任何个人 App 的后台。

## 安全模型

- **只处理清单内、当前用户（user 0）已安装的系统组件**；用户安装的 App 永远不会被本工具选中
- 代码内有硬保护名单（如 `com.miui.powerkeeper`、`com.qualcomm.qti.services.systemhelper`、系统框架/设置/电话/联系人存储等），即使规则误写也不会动
- 每个动作都**先备份快照再执行**，执行后读回核验；`pm uninstall` 失败会自动降级为 `pm disable-user`
- 卸载组件会**清除该组件在主用户空间中的自身数据**（不会清除你的个人 App 数据）；恢复依靠系统保留的 APK（`cmd package install-existing`）
- 卸载后的系统组件可能被 OTA 或应用商店更新**恢复**，重新运行即可；还原只针对上次快照记录的改动
- 所有操作在本机完成，程序不采集/上传数据；唯一的联网行为是首次缺失 adb 时下载 Google 官方 platform-tools（需你点确认）

## Windows 沙箱验证（已通过）

验证工作流：[`verify-windows.yml`](.github/workflows/verify-windows.yml)，在 GitHub Actions 的真实 Windows runner 上执行：

1. 编译 `RootlessTune.exe` 和假 `adb.exe`（模拟 Redmi K60 Pro / HyperOS 3，具备包状态、设置、缓存和 dexopt 行为）
2. 启动 GUI，用 UI Automation 依次点击「一键优化」「确认」「还原上次优化」「确认」
3. 断言：4 个遥测/广告组件被卸载、`com.mfashiongallery.emag` 卸载失败后自动降级停用、无关/OEM 保护/用户 App 未被动、6 个系统设置生效、缓存释放 10 GB、ART 编译优化完成、还原后包与设置全部恢复
4. 上传截图、`verify.log`、`adb.log`、状态快照

最近一次结果：`RESULT: PASS / FAILURES: 0`（35 项断言全部通过）。产物见 [`docs/verification/verify.log`](docs/verification/verify.log)、[`docs/verification/verify-summary.txt`](docs/verification/verify-summary.txt) 与截图：

![preview](docs/verification/01_preview.png)
![result](docs/verification/04_optimized_result.png)

验证中发现并修复的问题：文本框 `\n` 未转 `\r\n` 导致 Windows 多行文本显示成一行。

如需在本机 Linux 上自建 KVM Windows 虚拟机验证，见 [`win-sandbox/README.md`](win-sandbox/README.md)。

## 构建

需要 Go（建议使用最新稳定版；`go.mod` 当前声明 1.26）：

```bash
# 运行单元测试（核心逻辑与假设备测试）
go test ./...

# 交叉编译 Windows 64 位 GUI 程序
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-H=windowsgui -s -w" \
  -o dist/RootlessTune-Windows-x64.exe ./cmd/rootless-tune
```

Windows 资源（图标、Manifest、版本信息）由提交在 `cmd/rootless-tune/rsrc_windows_amd64.syso` 中的文件提供。重新生成：

```bash
python3 scripts/make_icon.py
go install github.com/tc-hib/go-winres@latest
$(go env GOPATH)/bin/go-winres simply --arch amd64 --manifest gui \
  --out cmd/rootless-tune/rsrc --icon assets/app.ico \
  --product-name RootlessTune --file-description "安卓免 Root 优化助手" \
  --product-version 0.1.0 --file-version 0.1.0 \
  --original-filename RootlessTune.exe
```

GitHub Actions 会在 Windows runner 上自动执行测试并上传构建产物，见 `.github/workflows/build-windows.yml`。

## 项目结构

```
cmd/rootless-tune/      Windows 入口（main_windows.go）、资源 syso
ui/                     walk 原生 Windows 界面（仅 windows 构建）
internal/core/          设备探测、清单匹配、执行、核验、快照与还原
internal/adb/           adb 调用、设备列表、platform-tools 定位与下载
internal/catalog/       内置遥测/广告清单（JSON）与厂商匹配
internal/appdata/       每用户数据目录（%AppData%\RootlessTune）
scripts/make_icon.py    生成图标
assets/                 图标
```

## 贡献清单

编辑 `internal/catalog/data/telemetry.json` 或 `ads.json`，每条字段：

```json
{
  "id": "xiaomi-analytics",
  "name": "统计分析",
  "vendors": ["xiaomi"],
  "carriers": ["中国移动"],
  "package": "com.miui.analytics",
  "verified": true,
  "requires": "adb",
  "note": "可选说明"
}
```

- `vendors`：`xiaomi` / `oppo` / `vivo` / `huawei` / `honor` / `meizu` / `motorola` / `nubia` / `samsung`，跨厂商写 `"*"`（品牌别名会自动归一：Redmi/POCO→小米，一加/realme→OPPO，iQOO→vivo；荣耀同时匹配华为旧组件）
- `verified`：是否已在真机验证；未验证的条目会在界面提示“未验证，请谨慎”
- `requires`：`adb` 或 `dhizuku-or-root`（受系统保护，纯 ADB 可能拦截）
- PR 请附上机型、系统版本、执行与还原结果；新增包请确认不是核心组件，且可用 `cmd package install-existing --user 0 <包名>` 恢复

## 已知限制

- 仅提供 Windows GUI；Linux/macOS 暂未提供界面（核心逻辑可测试/可自行封装）
- 广告清单目前只有小米/Redmi/POCO 实测项，其他厂商需要社区补充
- 受系统保护组件（如 vivo `com.vivo.devicereg`）纯 ADB 无法保证成功，界面会如实标记失败原因
- 系统更新后组件可能复活，需重新执行

## 许可与致谢

- 本项目使用 MIT 协议，见 `LICENSE`
- 运营商遥测组件清单参考 [TelemetryCleaner](https://github.com/Eynnzerr/TelemetryCleaner)（MIT，Copyright (c) 2026 Eynnzerr），详见 `NOTICE`
- 内置小米系统遥测/广告清单来自对 Redmi K60 Pro（HyperOS 3）的实测
- 与小米、红米、OPPO 等任何厂商均无关联；使用本工具的风险由使用者自行承担
