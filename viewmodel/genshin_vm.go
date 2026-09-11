package viewmodel

import (
	"wwtool/genshin"
	"wwtool/lib"
	"wwtool/model"
)

// GenshinViewModel 原神相关操作的 viewmodel
//
// GenshinPath 原为 fyne binding.String，现在改为普通字段（由界面负责刷新）。
type GenshinViewModel struct {
	config     *model.Config
	genshinLib genshin.Lib

	// GenshinPath 原神游戏本体可执行文件路径
	GenshinPath string
}

// 设置原神游戏路径
func (vm *GenshinViewModel) SetGenshinPath(name string) {
	vm.GenshinPath = name
	vm.config.GenshinPath = name
	vm.genshinLib.SetGameFile(name)
	_ = model.SaveConfig()
}

// 切换原神服务器
func (vm *GenshinViewModel) SwitchServer(server byte) {
	vm.genshinLib.ServerConfig(server)
}

// 运行原神游戏
func (vm *GenshinViewModel) RunGenshin() (err error) {
	if vm.GenshinPath == "" {
		return nil
	}
	_, err = lib.RunExe(vm.GenshinPath, true)
	return
}

func NewGenshinViewModel() *GenshinViewModel {
	config, _ := model.LoadConfig()

	gVM := GenshinViewModel{
		config:     config,
		genshinLib: *genshin.NewLib(),
	}

	if len(config.GenshinPath) > 0 {
		gVM.GenshinPath = config.GenshinPath
	}
	gVM.genshinLib.SetGameFile(config.GenshinPath)

	return &gVM
}
