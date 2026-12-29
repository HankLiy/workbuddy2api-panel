//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// fork 自有补丁：托盘菜单「开机自启」「自动打开面板」开关（只读写当前用户注册表，不动系统/用户环境变量）。
// 开机自启通过独立的 %APPDATA%\workbuddy2api\wb2api-autostart.vbs 静默拉起本进程，
// 固定工作目录并传绝对路径 -config；是否自动弹面板统一由注册表开关 autoOpenPanelAllowed 控制。

const (
	autoStartRunKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	autoStartRunValue = "wb2api-panel"
)

func autoStartRunKeyOpen(mode uint32) (registry.Key, error) {
	return registry.OpenKey(registry.CURRENT_USER, autoStartRunKey, mode)
}

func autoStartVBSPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "workbuddy2api", "wb2api-autostart.vbs")
}

func autoStartEnabled() bool {
	key, err := autoStartRunKeyOpen(registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	cmd, _, err := key.GetStringValue(autoStartRunValue)
	return err == nil && strings.TrimSpace(cmd) != ""
}

func resolveSelfConfig() (exePath, cfgPath string, err error) {
	exePath, err = os.Executable()
	if err != nil {
		return "", "", err
	}
	exePath, _ = filepath.Abs(exePath)

	cfgArg := "config.json"
	for i := 1; i < len(os.Args); i++ {
		a := os.Args[i]
		if a == "-config" && i+1 < len(os.Args) {
			cfgArg = os.Args[i+1]
			break
		}
		if strings.HasPrefix(a, "-config=") {
			cfgArg = strings.TrimPrefix(a, "-config=")
			break
		}
	}
	cfgPath, err = filepath.Abs(cfgArg)
	return exePath, cfgPath, err
}

func vbsQuote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func enableAutoStart() error {
	exePath, cfgPath, err := resolveSelfConfig()
	if err != nil {
		return err
	}
	vbsPath := autoStartVBSPath()
	if err := os.MkdirAll(filepath.Dir(vbsPath), 0o700); err != nil {
		return err
	}
	exeDir := filepath.Dir(exePath)
	content := strings.Join([]string{
		`Set sh = CreateObject("WScript.Shell")`,
		`sh.CurrentDirectory = ` + vbsQuote(exeDir),
		`sh.Run ` + vbsQuote(`"`+exePath+`" -config "`+cfgPath+`"`) + `, 0, False`,
	}, "\r\n") + "\r\n"
	if err := os.WriteFile(vbsPath, []byte(content), 0o600); err != nil {
		return err
	}

	wscript := filepath.Join(os.Getenv("SystemRoot"), "System32", "wscript.exe")
	runCmd := fmt.Sprintf(`"%s" "%s"`, wscript, vbsPath)

	key, _, err := registry.CreateKey(registry.CURRENT_USER, autoStartRunKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(autoStartRunValue, runCmd)
}

func disableAutoStart() error {
	key, err := autoStartRunKeyOpen(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.DeleteValue(autoStartRunValue); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

func toggleAutoStart() (bool, error) {
	if autoStartEnabled() {
		return false, disableAutoStart()
	}
	return true, enableAutoStart()
}

// 「自动打开面板」开关：默认开启；HKCU\Software\workbuddy2api 的 DWORD NoBrowserAutoOpen=1 表示关闭。
const (
	autoOpenRegKey   = `Software\workbuddy2api`
	autoOpenRegValue = "NoBrowserAutoOpen"
)

func autoOpenPanelAllowed() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, autoOpenRegKey, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer key.Close()
	v, _, err := key.GetIntegerValue(autoOpenRegValue)
	if err != nil {
		return true
	}
	return v == 0
}

func setAutoOpenPanelAllowed(allowed bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, autoOpenRegKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	var dword uint32 = 0
	if !allowed {
		dword = 1
	}
	return key.SetDWordValue(autoOpenRegValue, dword)
}

func toggleAutoOpenPanel() (bool, error) {
	next := !autoOpenPanelAllowed()
	return next, setAutoOpenPanelAllowed(next)
}
