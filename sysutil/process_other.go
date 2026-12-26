//go:build !windows

package sysutil

import "fmt"

// IsProcessRunning 非 Windows 平台(鸣潮仅支持 Windows)直接返回未运行
func IsProcessRunning(exeName string) (bool, error) {
	return false, nil
}

// KillProcessByName 非 Windows 平台不支持进程管理
func KillProcessByName(exeName string) error {
	return fmt.Errorf("当前平台不支持进程管理")
}
