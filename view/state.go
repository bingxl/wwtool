package view

import "wwtool/viewmodel"

// uiState 保存需要跨组件树重建保留的界面状态。
//
// gogpu/ui 的输入组件（textfield / checkbox）内部状态会在重建时丢失，
// 因此表单的当前值统一保存在这里，重建时用 InitialValue 回填。
//
// 各个子页面的 viewmodel 也缓存在这里，避免每次重建都重新创建而丢失
// 已获取的数据（例如库街区小组件）。
type uiState struct {
	addGame  addGameForm
	addToken addTokenForm
	addTool  addToolForm

	// lastPickDir 记住上一次文件/目录选择的位置
	lastPickDir string

	// tabIndex 记住当前选中的标签页，重建时恢复
	tabIndex int

	// 展开状态，重建时恢复
	addGameExpanded  bool
	addTokenExpanded bool
	addToolExpanded  bool

	genshin   *viewmodel.GenshinViewModel
	kujiequ   *viewmodel.KujiequViewModel
	thirdTool *viewmodel.ThirdToolsViewModel
}

type addGameForm struct {
	name  string
	path  string
	multi bool
	err   string
}

type addTokenForm struct {
	token   string
	devcode string
	err     string
}

type addToolForm struct {
	path string
	err  string
}

func newUIState() *uiState {
	return &uiState{}
}

// Genshin 返回（惰性创建并缓存的）原神 viewmodel
func (s *uiState) Genshin() *viewmodel.GenshinViewModel {
	if s.genshin == nil {
		s.genshin = viewmodel.NewGenshinViewModel()
	}
	return s.genshin
}

// Kujiequ 返回（惰性创建并缓存的）库街区 viewmodel
func (s *uiState) Kujiequ() *viewmodel.KujiequViewModel {
	if s.kujiequ == nil {
		s.kujiequ = viewmodel.NewKujiequViewModel()
	}
	return s.kujiequ
}

// ThirdTools 返回（惰性创建并缓存的）第三方工具 viewmodel
func (s *uiState) ThirdTools() *viewmodel.ThirdToolsViewModel {
	if s.thirdTool == nil {
		s.thirdTool = viewmodel.NewThirdToolsViewModel()
	}
	return s.thirdTool
}
