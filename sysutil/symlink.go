package sysutil

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// IsSymlinkTo 判断 src 是否已经软链接到 target
//
// src 不存在时返回 false 与错误
func IsSymlinkTo(src, target string) (bool, error) {
	srcReal, err := filepath.EvalSymlinks(src)
	if err != nil {
		return false, fmt.Errorf("解析软链接源路径失败: %w", err)
	}
	targetReal, err := filepath.EvalSymlinks(target)
	if err != nil {
		return false, fmt.Errorf("解析软链接目标路径失败: %w", err)
	}
	return srcReal == targetReal, nil
}

// CreateSymlink 将 src 软链接到 target
//
// src 已经指向 target 时不做任何操作; 否则先删除 src 再重建。
// target 不存在时, 由 createTarget 决定是否创建它。
//
// 注意: Windows 下创建软链接需要管理员权限
func CreateSymlink(src, target string, createTarget bool) error {
	if linked, _ := IsSymlinkTo(src, target); linked {
		return nil
	}

	if err := os.Remove(src); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除旧的软链接 %s 失败: %w", src, err)
	}

	if _, err := os.Stat(target); os.IsNotExist(err) {
		if !createTarget {
			slog.Error("软链接目标不存在", "target", target)
			return fmt.Errorf("软链接目标不存在: %s", target)
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			slog.Error("创建软链接目标目录失败", "target", target, "err", err)
			return fmt.Errorf("创建软链接目标目录 %s 失败: %w", target, err)
		}
	} else if err != nil {
		return fmt.Errorf("读取软链接目标 %s 失败: %w", target, err)
	}

	if err := os.Symlink(target, src); err != nil {
		return fmt.Errorf("创建软链接 %s -> %s 失败: %w", src, target, err)
	}
	return nil
}
