package service

import (
	"path/filepath"
	"slices"

	"wwtool/model"
	"wwtool/sysutil"
)

// Tools 第三方小工具管理
//
// 工具以完整路径存储, 对外以文件名为标识(界面下拉框只展示文件名)
type Tools struct {
	cfg *model.Config
}

func newTools(cfg *model.Config) *Tools {
	return &Tools{cfg: cfg}
}

// Names 返回工具名称列表(取路径 basename)
func (t *Tools) Names() []string {
	names := make([]string, len(t.cfg.ThirdTools))
	for i, path := range t.cfg.ThirdTools {
		names[i] = NameOfTool(path)
	}
	return names
}

// NameOfTool 通过完整路径获取工具名称(basename)
func NameOfTool(path string) string {
	return filepath.Base(path)
}

// Path 返回指定名称对应的完整路径, 不存在返回空串
func (t *Tools) Path(name string) string {
	if i := t.IndexOf(name); i >= 0 {
		return t.cfg.ThirdTools[i]
	}
	return ""
}

// Add 添加可执行文件路径, 已存在则忽略
func (t *Tools) Add(path string) {
	if slices.Contains(t.cfg.ThirdTools, path) {
		return
	}
	t.cfg.ThirdTools = append(t.cfg.ThirdTools, path)
}

// Remove 删除指定名称的工具
func (t *Tools) Remove(name string) error {
	i := t.IndexOf(name)
	if i < 0 {
		return ErrToolNotFound
	}
	t.cfg.ThirdTools = slices.Delete(t.cfg.ThirdTools, i, i+1)
	return nil
}

// IndexOf 通过工具名称获取索引, 不存在返回 -1
func (t *Tools) IndexOf(name string) int {
	if name == "" {
		return -1
	}
	return slices.Index(t.Names(), name)
}

// Run 启动指定名称的工具
func (t *Tools) Run(name string) error {
	i := t.IndexOf(name)
	if i < 0 {
		return ErrToolNotFound
	}
	return sysutil.RunExe(t.cfg.ThirdTools[i], true)
}
