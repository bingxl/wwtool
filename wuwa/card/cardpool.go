package card

// 鸣潮抽卡记录的获取, 合并与存储

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"time"
)

// ------- 存储格式 -------

// CardRecord 抽卡记录的持久化格式
type CardRecord struct {
	Info map[string]string                `json:"info"`
	List map[string]map[string][]CardInfo `json:"list"` // {playerID: {cardType: []CardInfo}}
}

// String 序列化为 JSON 字符串
func (c CardRecord) String() string {
	data, _ := json.MarshalIndent(c, "", "\t")
	return string(data)
}

// Parse 从 JSON 字符串解析
func (c *CardRecord) Parse(data string) error {
	return json.Unmarshal([]byte(data), c)
}

// SetCards 设置指定玩家的各卡池记录
func (c *CardRecord) SetCards(playerID string, cards map[string][]CardInfo) {
	if cards == nil {
		return
	}
	if c.List == nil {
		c.List = map[string]map[string][]CardInfo{}
	}
	c.List[playerID] = cards
}

// Valid 检查记录是否有效
func (c CardRecord) Valid() bool {
	return len(c.List) != 0
}

// CardInfo 抽卡记录单条
type CardInfo struct {
	CardPoolType string      `json:"cardPoolType"` // 卡池类型
	ResourceID   json.Number `json:"resourceId"`   // 资源 ID
	QualityLevel json.Number `json:"qualityLevel"` // 资源品质
	ResourceType string      `json:"resourceType"` // 资源类型
	Name         string      `json:"name"`         // 名字
	Count        json.Number `json:"count"`        // 数量
	Time         string      `json:"time"`         // 抽取时间, 格式 2019-04-19 14:27:27
}

// ------- 区域与请求地址 -------

// regionByPlayerID playerID 首字符到 (请求地址, 区域名) 的映射
var regionByPlayerID = map[byte]struct {
	url     string
	country string
}{
	'1': {RECORD_REQUEST_URL_CN, "国服"},
	'6': {RECORD_REQUEST_URL_OVERSEA, "Eu"},
	'7': {RECORD_REQUEST_URL_OVERSEA, "Asia"},
	'8': {RECORD_REQUEST_URL_OVERSEA, "HMT (HK, MO, TW)"},
	'9': {RECORD_REQUEST_URL_OVERSEA, "SEA"},
}

// ------- 抽卡记录获取 -------

// CardPool 抽卡记录获取器
type CardPool struct {
	params     map[string]string // 抽卡链接中的参数
	requestURL string            // 区域对应的请求地址
	country    string            // 区域名称
	store      CardStore         // 记录存储
}

// NewCardPool 创建抽卡记录获取器并立即执行完整同步流程
func NewCardPool(params url.Values) *CardPool {
	p := map[string]string{}
	for k, v := range params {
		p[k] = v[0]
	}

	store := &CardStoreToFile{
		FilePath: filepath.Join("data", "cardPool-"+p["player_id"]+".json"),
	}
	pool := &CardPool{params: p, store: store}
	pool.Sync()
	return pool
}

// Sync 加载本地记录, 查询所有卡池的最新数据, 合并后保存
func (c *CardPool) Sync() {
	cards, err := c.loadData()
	if err != nil {
		slog.Error("加载本地抽卡记录失败", "err", err)
		cards = map[string][]CardInfo{}
	}

	for poolType, poolName := range CARD_TYPE {
		newCards, err := c.query(poolType)
		if err != nil {
			slog.Error("查询卡池失败", "卡池", poolName, "err", err)
			continue
		}
		cards[poolName] = mergeCards(cards[poolName], newCards)
	}

	if err := c.saveData(cards); err != nil {
		slog.Error("保存抽卡记录失败", "err", err)
	}
}

// saveData 保存指定玩家的记录
func (c *CardPool) saveData(records map[string][]CardInfo) error {
	record := CardRecord{}
	record.SetCards(c.params["player_id"], records)
	return c.store.Save(record)
}

// loadData 加载指定玩家的本地记录
func (c *CardPool) loadData() (map[string][]CardInfo, error) {
	record, err := c.store.Load()
	if err != nil {
		return nil, err
	}
	return record.List[c.params["player_id"]], nil
}

// resolveRegion 根据 playerID 首字符确定请求地址与区域
func (c *CardPool) resolveRegion() error {
	playerID := c.params["player_id"]
	if playerID == "" {
		return errors.New("player_id 为空")
	}
	region, ok := regionByPlayerID[playerID[0]]
	if !ok {
		return fmt.Errorf("无法识别区域, player_id 格式不正确: %s", playerID)
	}
	c.requestURL = region.url
	c.country = region.country
	return nil
}

// query 请求指定卡池类型的抽卡记录
func (c *CardPool) query(cardPoolType int) ([]CardInfo, error) {
	if err := c.resolveRegion(); err != nil {
		return nil, err
	}

	reqParam := map[string]any{
		"playerId":     c.params["player_id"],
		"languageCode": c.params["lang"],
		"serverId":     c.params["svr_id"],
		"recordId":     c.params["record_id"],
		"cardPoolId":   c.params["resources_id"],
		"cardPoolType": cardPoolType,
	}

	paramJSON, err := json.Marshal(reqParam)
	if err != nil {
		return nil, err
	}
	slog.Debug("请求抽卡记录", "param", string(paramJSON))

	res, err := http.Post(c.requestURL, "application/json", bytes.NewReader(paramJSON))
	if err != nil {
		return nil, fmt.Errorf("请求抽卡记录失败: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取抽卡记录失败, http 状态码: %d", res.StatusCode)
	}

	var result struct {
		Code int        `json:"code"` // 0 成功, 非 0 失败
		Data []CardInfo `json:"data"`
		Msg  string     `json:"msg"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析抽卡记录失败: %w", err)
	}
	if result.Code != 0 {
		return nil, errors.New(result.Msg)
	}
	return result.Data, nil
}

// mergeCards 合并新旧抽卡记录
//
// 新旧记录均从新到旧排序; 新记录拥有最近数据, 旧记录补充更早的历史
func mergeCards(oldCards, newCards []CardInfo) []CardInfo {
	if len(oldCards) == 0 {
		return newCards
	}
	if len(newCards) == 0 {
		return oldCards
	}

	const timeFormat = "2006-01-02 15:04:05"

	// 记录从新到旧排序, 比较函数需反转时间先后
	timeCmp := func(card CardInfo, t time.Time) int {
		cardTime, _ := time.Parse(timeFormat, card.Time)
		switch {
		case cardTime.Before(t):
			return 1 // card 更早, 排在 t 之后
		case cardTime.After(t):
			return -1
		default:
			return 0
		}
	}

	// 以旧记录中最新一条的时间为锚点, 在新记录中定位分界
	anchor, err := time.Parse(timeFormat, oldCards[0].Time)
	if err != nil {
		slog.Error("解析时间失败", "time", oldCards[0].Time, "err", err)
		return nil
	}

	if index, found := slices.BinarySearchFunc(newCards, anchor, timeCmp); found {
		// 新旧记录有交集: 新记录的前半部分 + 全部旧记录
		return append(newCards[:index], oldCards...)
	}
	// 无交集: 直接拼接
	return append(newCards, oldCards...)
}
