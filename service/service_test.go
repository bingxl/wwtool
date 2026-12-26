package service

import (
	"errors"
	"path/filepath"
	"testing"

	"wwtool/model"
)

// newTestServices 基于内置默认配置与临时存储构建服务集合
func newTestServices(t *testing.T) (*Services, *model.Config, *model.Store) {
	t.Helper()
	cfg, err := model.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	store := model.NewStore(model.FileStorage{
		Path: filepath.Join(t.TempDir(), "config.yaml"),
	})
	return New(store, cfg), cfg, store
}

// TestWuwaAddAndSelect 添加游戏后应能按别名查到并成为选中项
func TestWuwaAddAndSelect(t *testing.T) {
	svc, _, _ := newTestServices(t)

	svc.Wuwa.Add("测试服", "D:/Games/Test", true)
	svc.Wuwa.Select("测试服")

	if !svc.Wuwa.ValidSelected() {
		t.Fatal("添加后应处于有效选中状态")
	}
	game, err := svc.Wuwa.Current()
	if err != nil {
		t.Fatalf("Current: %v", err)
	}
	if game.Path != "D:/Games/Test" || !game.HasMultipleServer {
		t.Fatalf("Current = %+v", game)
	}

	// 同名添加应替换而不是追加
	svc.Wuwa.Add("测试服", "D:/Games/Test2", false)
	if len(svc.Wuwa.Names()) != 2 { // 默认配置自带一个游戏路径
		t.Fatalf("Names = %v, 同名应替换", svc.Wuwa.Names())
	}
}

// TestWuwaAddRejectsEmpty 名称或路径为空时应返回哨兵错误
func TestWuwaAddRejectsEmpty(t *testing.T) {
	svc, _, _ := newTestServices(t)
	before := len(svc.Wuwa.Names())

	if err := svc.Wuwa.Add("", "D:/Games/Test", true); !errors.Is(err, ErrEmptyGameName) {
		t.Fatalf("空名称 err = %v, want ErrEmptyGameName", err)
	}
	if err := svc.Wuwa.Add("空路径", "", true); !errors.Is(err, ErrEmptyGamePath) {
		t.Fatalf("空路径 err = %v, want ErrEmptyGamePath", err)
	}
	if len(svc.Wuwa.Names()) != before {
		t.Fatal("空名称/空路径不应写入配置")
	}
}

// TestWuwaRemoveClearsSelection 删除选中项后不应保留无效的选中状态
func TestWuwaRemoveClearsSelection(t *testing.T) {
	svc, _, _ := newTestServices(t)
	svc.Wuwa.Add("测试服", "D:/Games/Test", true)
	svc.Wuwa.Select("测试服")

	svc.Wuwa.Remove("测试服")
	if svc.Wuwa.Selected() != "" {
		t.Fatalf("删除后 Selected 应清空, got %q", svc.Wuwa.Selected())
	}
	if svc.Wuwa.ValidSelected() {
		t.Fatal("删除后不应处于有效选中状态")
	}
}

// TestWuwaSyncConfig 保存前应把选中项与软链接配置写回 Config
func TestWuwaSyncConfig(t *testing.T) {
	svc, cfg, _ := newTestServices(t)
	svc.Wuwa.Add("测试服", "D:/Games/Test", true)
	svc.Wuwa.Select("测试服")

	if err := svc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if cfg.LastSelectedPath != svc.Wuwa.IndexOf("测试服") {
		t.Fatalf("LastSelectedPath = %d", cfg.LastSelectedPath)
	}
}

// TestWuwaRunWithoutSelection 未选中游戏时启动/切服都应报错
func TestWuwaRunWithoutSelection(t *testing.T) {
	svc, _, _ := newTestServices(t)
	svc.Wuwa.Select("")

	if err := svc.Wuwa.Run(); err == nil {
		t.Fatal("未选中时 Run 应返回错误")
	}
	if err := svc.Wuwa.SwitchServer("官服"); err == nil {
		t.Fatal("未选中时 SwitchServer 应返回错误")
	}
}

// TestWuwaCanSwitchServer 切服按钮的可用状态随选中游戏的多服属性变化
func TestWuwaCanSwitchServer(t *testing.T) {
	svc, _, _ := newTestServices(t)
	svc.Wuwa.Add("单服", "D:/Games/Single", false)
	svc.Wuwa.Add("多服", "D:/Games/Multi", true)

	svc.Wuwa.Select("")
	if svc.Wuwa.CanSwitchServer() {
		t.Fatal("未选中时不应允许切服")
	}
	svc.Wuwa.Select("单服")
	if svc.Wuwa.CanSwitchServer() {
		t.Fatal("单服游戏不应允许切服")
	}
	svc.Wuwa.Select("多服")
	if !svc.Wuwa.CanSwitchServer() {
		t.Fatal("多服游戏应允许切服")
	}
	svc.Wuwa.Select("单服")
	if svc.Wuwa.CanSwitchServer() {
		t.Fatal("切回单服游戏后应重新禁用切服")
	}
}

// TestToolsAddAndRemove 工具按路径去重存储, 按文件名删除
func TestToolsAddAndRemove(t *testing.T) {
	svc, _, _ := newTestServices(t)

	svc.Tools.Add("D:/Tools/a.exe")
	svc.Tools.Add("D:/Tools/a.exe") // 重复应被忽略
	svc.Tools.Add("D:/Tools/b.exe")
	if len(svc.Tools.Names()) != 2 {
		t.Fatalf("Names = %v", svc.Tools.Names())
	}

	if err := svc.Tools.Remove("a.exe"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if svc.Tools.IndexOf("a.exe") != -1 {
		t.Fatal("a.exe 应已删除")
	}
	if err := svc.Tools.Remove("不存在.exe"); !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("删除不存在的工具 err = %v, want ErrToolNotFound", err)
	}
	// 启动不存在的程序应返回哨兵错误而不是 panic
	if err := svc.Tools.Run("不存在.exe"); !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("启动不存在的程序 err = %v, want ErrToolNotFound", err)
	}
}

// TestToolsPath 按名称查完整路径, 不存在返回空串
func TestToolsPath(t *testing.T) {
	svc, _, _ := newTestServices(t)
	svc.Tools.Add("D:/Tools/a.exe")
	if got, want := svc.Tools.Path("a.exe"), "D:/Tools/a.exe"; got != want {
		t.Fatalf("Path(a.exe) = %q, want %q", got, want)
	}
	if got := svc.Tools.Path("不存在.exe"); got != "" {
		t.Fatalf("Path(不存在.exe) = %q, want 空串", got)
	}
}

// TestKujiequTokens token 增删与选中态维护
func TestKujiequTokens(t *testing.T) {
	svc, _, _ := newTestServices(t)

	svc.Kujiequ.AddToken("t1", "d1")
	svc.Kujiequ.Select("t1")
	if len(svc.Kujiequ.Tokens()) != 1 {
		t.Fatalf("Tokens = %v", svc.Kujiequ.Tokens())
	}

	svc.Kujiequ.DeleteToken("t1")
	if len(svc.Kujiequ.Tokens()) != 0 {
		t.Fatal("token 应已删除")
	}
	if svc.Kujiequ.Selected() != "" {
		t.Fatal("删除后 Selected 应清空")
	}

	// 未选中 token 时应返回哨兵错误而不是 panic
	if _, err := svc.Kujiequ.Signin(); !errors.Is(err, ErrTokenNotSelected) {
		t.Fatalf("Signin err = %v, want ErrTokenNotSelected", err)
	}
	if _, err := svc.Kujiequ.Widgets(); !errors.Is(err, ErrTokenNotSelected) {
		t.Fatalf("Widgets err = %v, want ErrTokenNotSelected", err)
	}
}

// TestGenshinRequiresPath 未设置原神路径时运行/切服都应返回哨兵错误
func TestGenshinRequiresPath(t *testing.T) {
	svc, cfg, store := newTestServices(t)
	cfg.GenshinPath = ""
	svc = New(store, cfg)

	if err := svc.Genshin.Run(); !errors.Is(err, ErrGenshinPathNotSet) {
		t.Fatalf("Run err = %v, want ErrGenshinPathNotSet", err)
	}
	if err := svc.Genshin.SwitchServer(0); !errors.Is(err, ErrGenshinPathNotSet) {
		t.Fatalf("SwitchServer err = %v, want ErrGenshinPathNotSet", err)
	}

	// 有路径但服务器标识非法
	cfg.GenshinPath = "D:/Genshin/YuanShen.exe"
	svc = New(store, cfg)
	if err := svc.Genshin.SwitchServer(0); !errors.Is(err, ErrUnsupportedServer) {
		t.Fatalf("非法服务器 err = %v, want ErrUnsupportedServer", err)
	}
}

// TestGenshinServers 服务器列表由 service 提供, 取值互不重复
func TestGenshinServers(t *testing.T) {
	svc, _, _ := newTestServices(t)
	servers := svc.Genshin.Servers()
	if len(servers) == 0 {
		t.Fatal("服务器列表不应为空")
	}
	seen := make(map[byte]bool)
	for _, s := range servers {
		if s.Label == "" {
			t.Fatal("服务器展示名不应为空")
		}
		if seen[s.Value] {
			t.Fatalf("服务器取值 %v 重复", s.Value)
		}
		seen[s.Value] = true
	}
}

// TestGenshinSetPathPersists 设置路径后应写回 Config, 空值被忽略
func TestGenshinSetPathPersists(t *testing.T) {
	svc, cfg, _ := newTestServices(t)

	svc.Genshin.SetPath("")
	if cfg.GenshinPath == "" {
		t.Fatal("空值不应覆盖已有配置")
	}

	svc.Genshin.SetPath("D:/Genshin/YuanShen.exe")
	if cfg.GenshinPath != "D:/Genshin/YuanShen.exe" {
		t.Fatalf("cfg.GenshinPath = %q", cfg.GenshinPath)
	}
}

// TestSaveRoundtrip 保存后重新加载, 服务状态应可恢复
func TestSaveRoundtrip(t *testing.T) {
	svc, _, store := newTestServices(t)
	svc.Wuwa.Add("测试服", "D:/Games/Test", true)
	svc.Wuwa.Select("测试服")
	svc.Kujiequ.AddToken("t1", "d1")
	svc.Tools.Add("D:/Tools/a.exe")

	if err := svc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reloaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	restored := New(store, reloaded)
	if restored.Wuwa.Selected() != "测试服" {
		t.Fatalf("Selected = %q", restored.Wuwa.Selected())
	}
	if len(restored.Kujiequ.Tokens()) != 1 {
		t.Fatalf("Tokens = %v", restored.Kujiequ.Tokens())
	}
	if len(restored.Tools.Names()) != 1 {
		t.Fatalf("Names = %v", restored.Tools.Names())
	}
}

// TestWuwaDefaultLaunchArgs 默认配置带 -krqlv=hd 启动参数
func TestWuwaDefaultLaunchArgs(t *testing.T) {
	svc, cfg, _ := newTestServices(t)
	if cfg.LaunchArgs != model.DefaultLaunchArgs {
		t.Fatalf("cfg.LaunchArgs = %q, want %q", cfg.LaunchArgs, model.DefaultLaunchArgs)
	}
	if got := svc.Wuwa.LaunchArgs(); got != model.DefaultLaunchArgs {
		t.Fatalf("LaunchArgs() = %q, want %q", got, model.DefaultLaunchArgs)
	}
	if got := svc.Wuwa.Krqlv(); got != DefaultKrqlv {
		t.Fatalf("Krqlv() = %q, want %q", got, DefaultKrqlv)
	}
}

// TestWuwaQualityLevels 档位选项由 service 提供: sd/hd/uhd 三档
func TestWuwaQualityLevels(t *testing.T) {
	svc, _, _ := newTestServices(t)
	levels := svc.Wuwa.QualityLevels()
	want := []string{"sd", "hd", "uhd"}
	if len(levels) != len(want) {
		t.Fatalf("QualityLevels() = %+v, want %d 档", levels, len(want))
	}
	seen := map[string]bool{}
	for i, lv := range levels {
		if lv.Value != want[i] {
			t.Errorf("第 %d 档 Value = %q, want %q", i, lv.Value, want[i])
		}
		if lv.Label == "" || seen[lv.Label] {
			t.Errorf("第 %d 档 Label = %q, 应非空且互不重复", i, lv.Label)
		}
		seen[lv.Label] = true
	}
}

// TestWuwaSetKrqlv 只替换 -krqlv 的取值, 其余参数原样保留
func TestWuwaSetKrqlv(t *testing.T) {
	tests := []struct {
		name   string
		before string
		level  string
		want   string
	}{
		{"替换默认档位", "-krqlv=hd", "uhd", "-krqlv=uhd"},
		{"保留前后其它参数", "-windowed -krqlv=hd -dx11", "sd", "-windowed -krqlv=sd -dx11"},
		{"参数在开头时不能吃掉空白", "-krqlv=hd -windowed", "uhd", "-krqlv=uhd -windowed"},
		{"缺失时追加", "-windowed", "uhd", "-windowed -krqlv=uhd"},
		{"空参数时追加", "", "sd", "-krqlv=sd"},
		{"大小写不敏感", "-KRQLV=HD", "sd", "-krqlv=sd"},
		{"非法档位忽略", "-krqlv=hd", "4k", "-krqlv=hd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, cfg, _ := newTestServices(t)
			cfg.LaunchArgs = tt.before
			svc.Wuwa.SetKrqlv(tt.level)
			if cfg.LaunchArgs != tt.want {
				t.Fatalf("LaunchArgs = %q, want %q", cfg.LaunchArgs, tt.want)
			}
		})
	}
}

// TestWuwaKrqlvParsing 从参数串解析当前档位
func TestWuwaKrqlvParsing(t *testing.T) {
	tests := []struct {
		args string
		want string
	}{
		{"-krqlv=hd", "hd"},
		{"-windowed -krqlv=UHD", "uhd"},
		{`-krqlv="sd"`, "sd"},
		{"-windowed", DefaultKrqlv},
		{"", DefaultKrqlv},
		{"-krqlv=custom", "custom"}, // 非法值原样返回, 不擅自改写用户配置
	}
	for _, tt := range tests {
		svc, cfg, _ := newTestServices(t)
		cfg.LaunchArgs = tt.args
		if got := svc.Wuwa.Krqlv(); got != tt.want {
			t.Errorf("Krqlv(%q) = %q, want %q", tt.args, got, tt.want)
		}
	}
}

// TestWuwaLaunchArgsPersist 界面同步进来的启动参数随配置一起保存
func TestWuwaLaunchArgsPersist(t *testing.T) {
	svc, _, store := newTestServices(t)
	svc.Wuwa.SetLaunchArgs("-krqlv=uhd -windowed")
	svc.Wuwa.SetKrqlv("sd")
	if err := svc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reloaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	restored := New(store, reloaded)
	if got, want := restored.Wuwa.LaunchArgs(), "-krqlv=sd -windowed"; got != want {
		t.Fatalf("LaunchArgs() = %q, want %q", got, want)
	}
}
