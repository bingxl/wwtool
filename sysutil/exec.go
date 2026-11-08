// Package sysutil 封装与操作系统交互的底层能力: 启动外部进程, 创建软链接
package sysutil

import (
	"fmt"
	"log/slog"
	"os/exec"
)

// RunExe 启动外部可执行文件
//
// exe 为可执行文件完整路径; detach 为 true 时让子进程脱离本进程独立运行
// (Windows 用 CREATE_NEW_PROCESS_GROUP, 其他平台用 Setsid),
// 这样启动游戏后退出本程序不会连带关闭游戏
func RunExe(exe string, detach bool) error {
	cmd := exec.Command(exe)
	if detach {
		cmd.SysProcAttr = exeDetachProcAttr
	}
	slog.Info("启动外部程序", "exe", exe, "detach", detach)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 %s 失败: %w", exe, err)
	}
	return nil
}
