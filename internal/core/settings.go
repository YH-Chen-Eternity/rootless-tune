package core

var telemetrySettings = []SettingSpec{
	{Namespace: "secure", Key: "upload_log_pref", Value: "0", Label: "关闭系统日志上传开关"},
	{Namespace: "global", Key: "send_action_app_error", Value: "0", Label: "关闭应用错误上报"},
}

var perfSettings = []SettingSpec{
	{Namespace: "global", Key: "window_animation_scale", Value: "0.5", Label: "窗口动画缩放"},
	{Namespace: "global", Key: "transition_animation_scale", Value: "0.5", Label: "过渡动画缩放"},
	{Namespace: "global", Key: "animator_duration_scale", Value: "0.5", Label: "动画程序时长缩放"},
	{Namespace: "global", Key: "wifi_scan_always_enabled", Value: "0", Label: "关闭后台 Wi-Fi 扫描"},
}

// ProtectedPackages is a hard-coded safety net: these packages are never
// uninstalled or disabled by the tool, even if a catalog lists them.
var ProtectedPackages = map[string]string{
	"com.miui.powerkeeper":                   "电量与性能核心组件",
	"com.qualcomm.qti.services.systemhelper": "高通底层服务",
	"com.android.systemui":                   "系统界面",
	"com.android.settings":                   "系统设置",
	"com.android.phone":                      "电话",
	"com.android.providers.settings":         "设置存储",
	"com.android.providers.telephony":        "短信/电话数据",
	"com.android.providers.contacts":         "联系人存储",
	"com.android.providers.media":            "媒体存储",
	"com.android.packageinstaller":           "应用安装器",
	"com.google.android.packageinstaller":    "应用安装器",
	"com.android.shell":                      "ADB Shell",
	"android":                                "系统框架",
}
