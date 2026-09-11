package viewmodel

import (
	"path/filepath"
	"slices"
	"sync"

	"wwtool/lib"
	"wwtool/model"
)

// ThirdToolsViewModel 第三方工具相关操作
//
// 包含增加/删除/获取/运行
//
// 原来的 BindThirdNames 是 fyne binding.StringList，现在改为普通字段，
// 由界面在数据变化后触发重建。
type ThirdToolsViewModel struct {
	mu     sync.RWMutex
	config *model.Config
}

// GetThirdToolsName 返回全部第三方工具的名字（文件名）
func (vm *ThirdToolsViewModel) GetThirdToolsName() []string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	names := make([]string, len(vm.config.ThirdTools))
	for i, v := range slices.All(vm.config.ThirdTools) {
		names[i] = filepath.Base(v)
	}
	return names
}

// GetThirdToolsPath 返回指定索引的工具路径
func (vm *ThirdToolsViewModel) GetThirdToolsPath(index int) string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	if index < 0 || index >= len(vm.config.ThirdTools) {
		return ""
	}
	return vm.config.ThirdTools[index]
}

// AddThirdTools 添加第三方工具路径
func (vm *ThirdToolsViewModel) AddThirdTools(pa string) {
	vm.mu.Lock()
	if slices.Contains(vm.config.ThirdTools, pa) {
		vm.mu.Unlock()
		return
	}
	vm.config.ThirdTools = append(vm.config.ThirdTools, pa)
	vm.mu.Unlock()

	_ = model.SaveConfig()
}

// RemoveThirdTools 删除指定索引的第三方工具
func (vm *ThirdToolsViewModel) RemoveThirdTools(index int) {
	vm.mu.Lock()
	if index >= 0 && index < len(vm.config.ThirdTools) {
		vm.config.ThirdTools = slices.Delete(vm.config.ThirdTools, index, index+1)
	}
	vm.mu.Unlock()

	_ = model.SaveConfig()
}

// RunExe 运行指定索引的第三方工具
func (vm *ThirdToolsViewModel) RunExe(index int) {
	if path := vm.GetThirdToolsPath(index); path != "" {
		_, _ = lib.RunExe(path, true)
	}
}

// NewThirdToolsViewModel 创建第三方工具 viewmodel
func NewThirdToolsViewModel() *ThirdToolsViewModel {
	// config 是全局单列模式
	config, _ := model.LoadConfig()

	return &ThirdToolsViewModel{config: config}
}
