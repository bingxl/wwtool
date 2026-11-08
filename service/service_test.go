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

// TestWuwaAddRejectsEmpty 名称或路径为空时应被忽略
func TestWuwaAddRejectsEmpty(t *testing.T) {
	svc, _, _ := newTestServices(t)
	before := len(svc.Wuwa.Names())

	svc.Wuwa.Add("", "D:/Games/Test", true)
	svc.Wuwa.Add("空路径", "", true)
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
	if svc.Wuwa.SelectedGame != "" {
		t.Fatalf("删除后 SelectedGame 应清空, got %q", svc.Wuwa.SelectedGame)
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
	if err := svc.Tools.Remove("不存在.exe"); err == nil {
		t.Fatal("删除不存在的工具应返回错误")
	}
	// 启动不存在的程序应返回错误而不是 panic
	if err := svc.Tools.Run("b.exe"); err == nil {
		t.Fatal("启动不存在的程序应返回错误")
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
	if svc.Kujiequ.SelectedToken != "" {
		t.Fatal("删除后 SelectedToken 应清空")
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
	if restored.Wuwa.SelectedGame != "测试服" {
		t.Fatalf("SelectedGame = %q", restored.Wuwa.SelectedGame)
	}
	if len(restored.Kujiequ.Tokens()) != 1 {
		t.Fatalf("Tokens = %v", restored.Kujiequ.Tokens())
	}
	if len(restored.Tools.Names()) != 1 {
		t.Fatalf("Names = %v", restored.Tools.Names())
	}
}
