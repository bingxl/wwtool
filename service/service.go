// Package service 应用业务层
//
// 只依赖 model / genshin / wuwa / sysutil / i18n, 不引用任何 UI 框架,
// 因此同一套业务可以被 mygo 界面、命令行或其它界面复用
//
// 配置由调用方注入(而非包级全局单例), 所有子服务共享同一个 *model.Config
//
// 与界面层的边界:
//   - 业务错误只返回哨兵值(见 errors.go), 不含面向用户的文案, 由界面层翻译
//   - 对外只暴露展示视图(如 WidgetView)而不是外部 API 的原始数据结构
//   - 翻译只用于"领域数据的展示名"(如服务器名称), 因为只有本包知道有哪些
package service

import (
	"log/slog"

	"wwtool/i18n"
	"wwtool/model"
)

// T 翻译函数, 仅用于领域数据的展示名
var T = i18n.T

// Services 业务服务集合
type Services struct {
	store *model.Store
	cfg   *model.Config

	// Wuwa 鸣潮: 多安装目录管理, 官服/b服切换, 抽卡链接
	Wuwa *Wuwa
	// Gacha 鸣潮抽卡记录: 获取, 存储, 账号切换与分析
	Gacha *Gacha
	// Genshin 原神: 游戏文件与服务器切换
	Genshin *Genshin
	// Kujiequ 库街区: token 管理, 签到, 小组件
	Kujiequ *Kujiequ
	// Tools 第三方小工具
	Tools *Tools
}

// New 基于已加载的配置创建服务集合
func New(store *model.Store, cfg *model.Config) *Services {
	wuwa := newWuwa(cfg)
	return &Services{
		store:   store,
		cfg:     cfg,
		Wuwa:    wuwa,
		Gacha:   newGacha(store, cfg, wuwa),
		Genshin: newGenshin(cfg),
		Kujiequ: newKujiequ(cfg),
		Tools:   newTools(cfg),
	}
}

// Save 保存配置
//
// 各子服务先把运行时状态同步回 Config, 再统一写盘
func (s *Services) Save() error {
	s.Wuwa.syncConfig()
	s.Gacha.syncConfig()
	slog.Debug("保存配置")
	return s.store.Save(s.cfg)
}
