package viewmodel

import (
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"wuwa/kujiequ"
	"wwtool/model"
)

// KujiequViewModel 库街区相关操作的 viewmodel
//
// 原来的 BindSelectedKujiequToken / BindRefreshKujiequWidget 是 fyne 的
// binding.String，现在改为普通字段，由界面在数据变化后触发重建。
//
// 网络请求（获取小组件 / 签到）很慢，绝对不能放在 UI 线程上执行：
// 这里只保存状态，调用方在后台 goroutine 中执行 FetchWidgets/Signin，
// 完成后再调用 view.Window.Invalidate() 刷新界面。
type KujiequViewModel struct {
	mu sync.RWMutex

	config        *model.Config
	selectedToken string // 当前选中的库街区 token

	widgets []kujiequ.WidgetResponseData // 已获取的小组件数据
	loading bool                         // 是否正在请求
	lastErr string                       // 最近一次请求的错误信息

	// loadedToken 记录已成功加载过小组件的 token
	loadedToken string
	// attemptedToken 记录已经自动尝试过的 token
	//
	// 界面每次重建都会请求「自动加载」，必须用这个标记保证失败时不会无限重试
	// （失败->重建->再请求->再失败的循环会把界面拖死）。手动点击按钮用 force 重试。
	attemptedToken string
	// signinResult 最近一次签到结果
	signinResult string
}

func NewKujiequViewModel() *KujiequViewModel {
	config, _ := model.LoadConfig()
	vm := &KujiequViewModel{config: config}
	if len(config.Tokens) != 0 {
		vm.selectedToken = config.Tokens[0].Token
	}

	return vm
}

// SelectedToken 返回当前选中的 token
func (vm *KujiequViewModel) SelectedToken() string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.selectedToken
}

// SetSelectedToken 设置当前选中的 token
func (vm *KujiequViewModel) SetSelectedToken(token string) {
	vm.mu.Lock()
	if vm.selectedToken != token {
		// 切换 token 后需要重新加载
		vm.attemptedToken = ""
		vm.loadedToken = ""
		vm.widgets = nil
		vm.lastErr = ""
	}
	vm.selectedToken = token
	vm.mu.Unlock()
}

// Widgets 返回上一次获取到的小组件数据
func (vm *KujiequViewModel) Widgets() []kujiequ.WidgetResponseData {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.widgets
}

// WidgetsState 一次性返回渲染小组件区域需要的状态
func (vm *KujiequViewModel) WidgetsState() (widgets []kujiequ.WidgetResponseData, loading bool, lastErr string) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.widgets, vm.loading, vm.lastErr
}

// SigninResult 返回最近一次签到结果（空表示还没有签到过）
func (vm *KujiequViewModel) SigninResult() string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.signinResult
}

// BeginFetch 尝试开始一次加载
//
// 返回 false 表示没有可用的 token、已有请求在进行中，或（非强制时）该 token
// 已经尝试过。只有返回 true 时调用方才应该启动后台 goroutine。
//
// force=false 用于「进入页面时自动加载」：同一个 token 只自动尝试一次，
// 失败后不再重试，否则重建界面会不断触发新的请求。
func (vm *KujiequViewModel) BeginFetch(force bool) bool {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.selectedToken == "" {
		return false
	}
	if vm.loading {
		return false
	}
	if !force && vm.attemptedToken == vm.selectedToken {
		return false
	}

	vm.loading = true
	vm.lastErr = ""
	vm.attemptedToken = vm.selectedToken
	return true
}

// FetchWidgets 获取小组件并保存结果（阻塞，需在后台 goroutine 中调用）
//
// 必须配合 BeginFetch 使用。返回后调用方负责触发界面刷新。
func (vm *KujiequViewModel) FetchWidgets() {
	vm.mu.RLock()
	token := vm.selectedToken
	vm.mu.RUnlock()

	widgets, err := vm.fetch(token)

	vm.mu.Lock()
	vm.loading = false
	if err != nil {
		vm.lastErr = err.Error()
		slog.Error("获取小组件失败", "err", err)
	} else {
		vm.widgets = widgets
		vm.loadedToken = token
		vm.lastErr = ""
	}
	vm.mu.Unlock()
}
func (vm *KujiequViewModel) fetch(token string) (widgets []kujiequ.WidgetResponseData, err error) {
	tk, err := vm.tokenByName(token)
	if err != nil {
		return nil, err
	}

	k := kujiequ.NewKujieQu(tk, nil)
	slog.Info("开始获取小组件")

	return k.GetAllWidgets()
}

// Signin 执行签到并保存结果（阻塞，需在后台 goroutine 中调用）
func (vm *KujiequViewModel) Signin() {
	vm.mu.RLock()
	token := vm.selectedToken
	vm.mu.RUnlock()

	tk, err := vm.tokenByName(token)
	if err != nil {
		vm.mu.Lock()
		vm.signinResult = err.Error()
		vm.mu.Unlock()
		return
	}

	result := kujiequ.StartSign([]kujiequ.Token{tk}, nil)
	if result == "" {
		result = "未获取到签到结果"
	}

	vm.mu.Lock()
	vm.signinResult = result
	// 签到后小组件里的签到状态会变化，下次进入页面时重新检查
	vm.loadedToken = ""
	vm.attemptedToken = ""
	vm.mu.Unlock()
}

// tokenByName 根据 token 字符串取出完整的 token 记录
func (vm *KujiequViewModel) tokenByName(token string) (kujiequ.Token, error) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	if token == "" {
		return kujiequ.Token{}, fmt.Errorf("未选中token")
	}
	for _, t := range vm.config.Tokens {
		if t.Token == token {
			return kujiequ.Token(t), nil
		}
	}
	return kujiequ.Token{}, fmt.Errorf("token 不存在，请重新添加")
}

// 添加库街区token
func (vm *KujiequViewModel) AddToken(token, devcode string) {
	vm.mu.Lock()
	vm.config.Tokens = append(vm.config.Tokens, model.KujiequToken{Token: token, Devcode: devcode})
	if vm.selectedToken == "" {
		vm.selectedToken = token
	}
	vm.mu.Unlock()

	_ = model.SaveConfig()
}

// GetTokens 返回全部 token
func (vm *KujiequViewModel) GetTokens() (tokens []string) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if vm.config.Tokens == nil {
		return
	}
	for _, t := range vm.config.Tokens {
		tokens = append(tokens, t.Token)
	}
	return
}

// 移除库街区token
func (vm *KujiequViewModel) DeleteToken(token string) {
	vm.mu.Lock()
	vm.config.Tokens = slices.DeleteFunc(vm.config.Tokens, func(t model.KujiequToken) bool {
		return t.Token == token
	})
	if vm.selectedToken == token {
		vm.selectedToken = ""
		if len(vm.config.Tokens) > 0 {
			vm.selectedToken = vm.config.Tokens[0].Token
		}
	}
	vm.widgets = nil
	vm.loadedToken = ""
	vm.attemptedToken = ""
	vm.mu.Unlock()

	_ = model.SaveConfig()
}
