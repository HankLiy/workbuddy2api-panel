//go:build !windows

package main

// 非 Windows 平台没有托盘菜单里的「自动打开面板」开关，保持上游原有环境变量行为。
func autoOpenPanelAllowed() bool { return true }
