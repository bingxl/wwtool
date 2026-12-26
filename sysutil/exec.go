// Package sysutil 封装与操作系统交互的底层能力: 启动外部进程, 创建软链接
package sysutil

import (
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"unicode"
	"unicode/utf8"
)

// RunExe 启动外部可执行文件
//
// exe 为可执行文件完整路径; args 为传给程序的命令行参数(可省略);
// detach 为 true 时让子进程脱离本进程独立运行
// (Windows 用 CREATE_NEW_PROCESS_GROUP, 其他平台用 Setsid),
// 这样启动游戏后退出本程序不会连带关闭游戏
func RunExe(exe string, detach bool, args ...string) error {
	cmd := exec.Command(exe, args...)
	if detach {
		cmd.SysProcAttr = exeDetachProcAttr
	}
	slog.Info("启动外部程序", "exe", exe, "args", args, "detach", detach)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 %s 失败: %w", exe, err)
	}
	return nil
}

// SplitArgs 把一整行命令行参数按空白切成参数列表, 供 RunExe 使用
//
// 支持单/双引号包裹含空格的参数(如 -log="C:\Program Files\a.log"),
// 引号本身不进入结果。反斜杠只在后面紧跟引号或反斜杠时作转义,
// 其余情况原样保留 —— Windows 路径里的反斜杠不能被吞掉。
func SplitArgs(s string) []string {
	var args []string
	var buf strings.Builder
	quote := rune(0) // 当前所在引号, 0 表示不在引号内
	inArg := false   // 是否正在累积一个参数(含空参数 "")

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size

		switch {
		case r == '\\' && i < len(s):
			next, nextSize := utf8.DecodeRuneInString(s[i:])
			if next == '"' || next == '\'' || next == '\\' {
				buf.WriteRune(next)
				i += nextSize
			} else {
				buf.WriteRune(r) // 保留 Windows 路径里的反斜杠
			}
			inArg = true
		case quote != 0 && r == quote:
			quote = 0
			inArg = true
		case quote == 0 && (r == '"' || r == '\''):
			quote = r
			inArg = true
		case quote == 0 && unicode.IsSpace(r):
			if inArg {
				args = append(args, buf.String())
				buf.Reset()
				inArg = false
			}
		default:
			buf.WriteRune(r)
			inArg = true
		}
	}
	if inArg {
		args = append(args, buf.String())
	}
	return args
}
