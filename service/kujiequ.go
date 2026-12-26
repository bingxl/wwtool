package service

import (
	"log/slog"
	"slices"

	"wwtool/kurobbs"
	"wwtool/model"
)

// Kujiequ 库街区签到与小组件
type Kujiequ struct {
	cfg *model.Config

	// selected 当前选中的库街区 token
	selected string
}

func newKujiequ(cfg *model.Config) *Kujiequ {
	k := &Kujiequ{cfg: cfg}
	if len(cfg.Tokens) != 0 {
		k.selected = cfg.Tokens[0].Token
	}
	return k
}

// Selected 返回当前选中的 token
func (k *Kujiequ) Selected() string {
	return k.selected
}

// Select 选中指定 token
func (k *Kujiequ) Select(token string) {
	k.selected = token
}

// Tokens 返回所有 token 列表
func (k *Kujiequ) Tokens() []string {
	tokens := make([]string, 0, len(k.cfg.Tokens))
	for _, t := range k.cfg.Tokens {
		tokens = append(tokens, t.Token)
	}
	return tokens
}

// AddToken 添加库街区 token
func (k *Kujiequ) AddToken(token, devcode string) {
	k.cfg.Tokens = append(k.cfg.Tokens, model.KujiequToken{Token: token, Devcode: devcode})
}

// DeleteToken 删除库街区 token
func (k *Kujiequ) DeleteToken(token string) {
	k.cfg.Tokens = slices.DeleteFunc(k.cfg.Tokens, func(t model.KujiequToken) bool {
		return t.Token == token
	})
	if k.selected == token {
		k.selected = ""
	}
}

// currentToken 把当前选中的 token 转成 kurobbs.Token, 未选中返回 ErrTokenNotSelected
func (k *Kujiequ) currentToken() (kurobbs.Token, error) {
	if k.selected == "" {
		return kurobbs.Token{}, ErrTokenNotSelected
	}
	for _, t := range k.cfg.Tokens {
		if t.Token == k.selected {
			return kurobbs.Token(t), nil
		}
	}
	return kurobbs.Token{}, ErrTokenNotSelected
}

// Widgets 获取库街区小组件(网络请求, 耗时操作)
//
// 返回的是展示视图而不是 API 原始响应, 界面层无需了解库街区的数据结构
func (k *Kujiequ) Widgets() ([]WidgetView, error) {
	tk, err := k.currentToken()
	if err != nil {
		return nil, err
	}
	slog.Info("开始获取小组件")
	client := kurobbs.NewClient(tk, nil)
	raw, err := client.GetAllWidgets()
	if err != nil {
		return nil, err
	}
	views := make([]WidgetView, 0, len(raw))
	for _, w := range raw {
		views = append(views, newWidgetView(w))
	}
	return views, nil
}

// Signin 库街区与角色签到(网络请求, 耗时操作), 返回签到结果文本
//
// 未选中 token 返回 ErrTokenNotSelected
func (k *Kujiequ) Signin() (string, error) {
	tk, err := k.currentToken()
	if err != nil {
		slog.Error("获取库街区 token 失败", "err", err)
		return "", err
	}
	return kurobbs.StartSign([]kurobbs.Token{tk}, nil), nil
}
