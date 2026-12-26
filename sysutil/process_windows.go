//go:build windows

package sysutil

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// findProcessIDsByName 枚举系统进程, 返回所有映像名(忽略大小写)匹配的 PID.
//
// 直接用 Win32 Toolhelp 快照枚举, 不再派生 tasklist 控制台进程, 因此
// GUI 程序轮询时也不会闪出黑框.
func findProcessIDsByName(exeName string) ([]uint32, error) {
	exeNameLower := strings.ToLower(exeName)

	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("枚举进程失败: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var pids []uint32
	var pe windows.ProcessEntry32
	// Process32First 要求先填 Size 字段(薄封装, 内部不会设置)
	pe.Size = uint32(unsafe.Sizeof(pe))

	// 快照里没有任何进程时 Process32First 会返回错误, 视为未匹配
	if err := windows.Process32First(snapshot, &pe); err != nil {
		return nil, nil
	}
	for {
		if name := windows.UTF16ToString(pe.ExeFile[:]); strings.ToLower(name) == exeNameLower {
			pids = append(pids, pe.ProcessID)
		}
		if err := windows.Process32Next(snapshot, &pe); err != nil {
			break
		}
	}
	return pids, nil
}

// IsProcessRunning 判断是否有指定映像名的进程在运行(Windows)
func IsProcessRunning(exeName string) (bool, error) {
	if exeName == "" {
		return false, nil
	}
	pids, err := findProcessIDsByName(exeName)
	if err != nil {
		return false, err
	}
	return len(pids) > 0, nil
}

// KillProcessByName 按映像名强制结束所有同名进程(Windows)
//
// 逐个 OpenProcess(PROCESS_TERMINATE) 后 TerminateProcess 强杀; 若某个
// 进程在枚举与结束之间已被外部关闭(句柄失效/无权限), 跳过即可.
func KillProcessByName(exeName string) error {
	if exeName == "" {
		return fmt.Errorf("进程名为空")
	}
	pids, err := findProcessIDsByName(exeName)
	if err != nil {
		return err
	}
	if len(pids) == 0 {
		return nil
	}

	var firstErr error
	for _, pid := range pids {
		handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		if err != nil {
			// 进程已退出或无权限, 视为已被处理
			continue
		}
		err = windows.TerminateProcess(handle, 0)
		windows.CloseHandle(handle)
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("结束进程 %s (PID %d) 失败: %w", exeName, pid, err)
		}
	}
	return firstErr
}
