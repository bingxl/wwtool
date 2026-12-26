package service

import (
	"fmt"
	"log/slog"

	"wwtool/model"
	"wwtool/wuwa/card"
)

// Gacha 鸣潮抽卡记录服务
//
// 游戏路径取自 Wuwa 当前选中的服务器(UI 中的游戏别名), 数据落在
// 配置文件同目录下的 data/<playerID>/ 下, 与参考项目目录结构一致
type Gacha struct {
	cfg      *model.Config
	wuwa     *Wuwa
	dataDir  string
	client   *card.Client
	selected string // 当前查看的游戏账号 ID
}

func newGacha(store *model.Store, cfg *model.Config, wuwa *Wuwa) *Gacha {
	dataDir := store.DataDir()
	return &Gacha{
		cfg:      cfg,
		wuwa:     wuwa,
		dataDir:  dataDir,
		client:   card.NewClient(dataDir),
		selected: cfg.GachaPlayerID,
	}
}

// syncConfig 把当前选中账号写回 Config
func (g *Gacha) syncConfig() {
	g.cfg.GachaPlayerID = g.selected
}

// DataDir 返回抽卡数据根目录(配置文件同目录下的 data)
func (g *Gacha) DataDir() string {
	return g.dataDir
}

// Accounts 返回本地已有抽卡记录的账号 ID 列表
func (g *Gacha) Accounts() []string {
	return card.Accounts(g.dataDir)
}

// Selected 返回当前选中的账号 ID
func (g *Gacha) Selected() string {
	return g.selected
}

// Select 切换当前查看的账号
func (g *Gacha) Select(id string) {
	g.selected = id
}

// GachaLink 从当前 UI 选中的游戏目录读取抽卡链接
func (g *Gacha) GachaLink() (string, error) {
	game, err := g.wuwa.Current()
	if err != nil {
		return "", err
	}
	link, err := card.GetLinkFromLog(game.Path)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrGachaLinkNotFound, err)
	}
	return link, nil
}

// FetchFromGame 从当前选中游戏目录提取抽卡链接并拉取/合并全部卡池记录
//
// 返回新获取到的游戏账号 ID
func (g *Gacha) FetchFromGame() (string, error) {
	link, err := g.GachaLink()
	if err != nil {
		return "", err
	}
	params, err := card.ParseParams(link)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrGachaLinkNotFound, err)
	}
	id, err := g.client.Fetch(params)
	if err != nil {
		return "", err
	}
	g.selected = id
	slog.Info("已更新抽卡记录", "playerID", id, "dataDir", g.dataDir)
	return id, nil
}

// Refresh 使用账号上次保存的请求参数刷新抽卡记录(参数有效期约 1 小时)
func (g *Gacha) Refresh() (string, error) {
	if g.selected == "" {
		return "", ErrNoGachaAccount
	}
	params, err := card.LoadParams(g.dataDir, g.selected)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoGachaAccount, err)
	}
	id, err := g.client.Fetch(params)
	if err != nil {
		return "", err
	}
	g.selected = id
	return id, nil
}

// ---- 抽卡分析展示视图 ----

// GachaPullView 单条五星/四星出货记录
type GachaPullView struct {
	Name         string
	ResourceID   int
	Count        int // 距上一次同星级出货的抽数
	Date         string
	Featured     bool
	ResourceType string
}

// GachaPoolView 单个卡池的分析展示视图
type GachaPoolView struct {
	PoolName      string
	Empty         bool
	TotalCount    int
	StartDate     string
	EndDate       string
	NoUpSSRPulls  int
	NoUpSRPulls   int
	SSRCount      int
	SRCount       int
	RCount        int
	SSRAvg        float64
	SSRMin        int
	SSRMax        int
	UpSSRCount    int
	UpSSRAvg      float64
	UpRate        float64
	NonBannerRate float64
	SRAvg         float64
	SRMin         int
	SRMax         int
	SSRItems      []GachaPullView
	SRItems       []GachaPullView
}

// GachaAnalysisView 账号抽卡分析展示视图
type GachaAnalysisView struct {
	PlayerID      string
	TotalPulls    int
	TotalStones   int64
	SSRCount      int
	SRCount       int
	RCount        int
	SSRAvg        float64
	UpSSRCount    int
	NonBannerRate float64
	StartDate     string
	EndDate       string
	Pools         []GachaPoolView
}

// Analysis 分析当前选中的账号; skipFirstSSR 为 true 时忽略最旧的一次五星及之前记录
func (g *Gacha) Analysis(skipFirstSSR bool) (GachaAnalysisView, error) {
	if g.selected == "" {
		return GachaAnalysisView{}, ErrNoGachaAccount
	}
	data, err := card.LoadPool(g.dataDir, g.selected)
	if err != nil {
		return GachaAnalysisView{}, fmt.Errorf("%w: %v", ErrGachaDataNotFound, err)
	}
	a := card.Analyze(g.selected, data, skipFirstSSR)

	view := GachaAnalysisView{
		PlayerID:      a.PlayerID,
		TotalPulls:    a.TotalPulls,
		TotalStones:   a.TotalStones,
		SSRCount:      a.SSRCount,
		SRCount:       a.SRCount,
		RCount:        a.RCount,
		SSRAvg:        a.SSRAvg,
		UpSSRCount:    a.UpSSRCount,
		NonBannerRate: a.NonBannerRate,
		StartDate:     a.StartDate,
		EndDate:       a.EndDate,
		Pools:         make([]GachaPoolView, 0, len(a.Pools)),
	}
	for _, p := range a.Pools {
		pv := GachaPoolView{
			PoolName:      card.PoolLabel(p.PoolName),
			Empty:         p.Empty,
			TotalCount:    p.TotalCount,
			StartDate:     p.StartDate,
			EndDate:       p.EndDate,
			NoUpSSRPulls:  p.NoUpSSRPulls,
			NoUpSRPulls:   p.NoUpSRPulls,
			SSRCount:      p.SSRCount,
			SRCount:       p.SRCount,
			RCount:        p.RCount,
			SSRAvg:        p.SSRAvg,
			SSRMin:        p.SSRMin,
			SSRMax:        p.SSRMax,
			UpSSRCount:    p.UpSSRCount,
			UpSSRAvg:      p.UpSSRAvg,
			UpRate:        p.UpRate,
			NonBannerRate: p.NonBannerRate,
			SRAvg:         p.SRAvg,
			SRMin:         p.SRMin,
			SRMax:         p.SRMax,
			SSRItems:      make([]GachaPullView, 0, len(p.SSRItems)),
			SRItems:       make([]GachaPullView, 0, len(p.SRItems)),
		}
		for _, item := range p.SSRItems {
			pv.SSRItems = append(pv.SSRItems, toPullView(item))
		}
		for _, item := range p.SRItems {
			pv.SRItems = append(pv.SRItems, toPullView(item))
		}
		view.Pools = append(view.Pools, pv)
	}
	return view, nil
}

func toPullView(item card.PullItem) GachaPullView {
	return GachaPullView{
		Name:         item.Name,
		ResourceID:   item.ResourceID,
		Count:        item.Count,
		Date:         item.Date,
		Featured:     item.Featured,
		ResourceType: item.ResourceType,
	}
}
