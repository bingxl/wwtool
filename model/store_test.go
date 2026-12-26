package model

import (
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	return NewStore(FileStorage{Path: filepath.Join(t.TempDir(), "config.yaml")})
}

// TestLoadDefaultWhenFileMissing 配置文件不存在时应回退到内置默认配置
func TestLoadDefaultWhenFileMissing(t *testing.T) {
	cfg, err := tempStore(t).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.GamePaths) == 0 {
		t.Fatal("默认配置应至少包含一个游戏路径")
	}
	if cfg.ExeName == "" {
		t.Fatal("默认配置应包含可执行文件名")
	}
	if cfg.LaunchArgs != DefaultLaunchArgs {
		t.Fatalf("默认启动参数 = %q, want %q", cfg.LaunchArgs, DefaultLaunchArgs)
	}
}

// storeWithYAML 用给定的 YAML 内容构造一个 Store, 模拟用户已有的配置文件
func storeWithYAML(t *testing.T, content string) *Store {
	t.Helper()
	fs := FileStorage{Path: filepath.Join(t.TempDir(), "config.yaml")}
	if err := fs.Write([]byte(content)); err != nil {
		t.Fatalf("写入测试配置: %v", err)
	}
	return NewStore(fs)
}

// TestLoadLaunchArgsCompat 旧配置缺字段时补默认值, 但用户显式配置的取值(含空串)必须保留
func TestLoadLaunchArgsCompat(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{"旧配置缺少字段", "exe-name: \"Wuthering Waves.exe\"\n", DefaultLaunchArgs},
		{"字段为空值", "exe-name: \"Wuthering Waves.exe\"\nlaunch-args: null\n", DefaultLaunchArgs},
		{"用户主动清空", "exe-name: \"Wuthering Waves.exe\"\nlaunch-args: \"\"\n", ""},
		{"用户自定义", "exe-name: \"Wuthering Waves.exe\"\nlaunch-args: \"-krqlv=uhd -windowed\"\n", "-krqlv=uhd -windowed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := storeWithYAML(t, tt.yaml).Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.LaunchArgs != tt.want {
				t.Fatalf("LaunchArgs = %q, want %q", cfg.LaunchArgs, tt.want)
			}
		})
	}
}

// TestSaveLaunchArgsRoundtrip 修改后的启动参数应能持久化
func TestSaveLaunchArgsRoundtrip(t *testing.T) {
	store := tempStore(t)
	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cfg.LaunchArgs = "-krqlv=sd -windowed"
	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.LaunchArgs != cfg.LaunchArgs {
		t.Fatalf("LaunchArgs = %q, want %q", got.LaunchArgs, cfg.LaunchArgs)
	}
}

// TestSaveLoadRoundtrip 保存后再读取, 关键字段应保持一致
func TestSaveLoadRoundtrip(t *testing.T) {
	store := tempStore(t)
	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	cfg.GenshinPath = "D:/Genshin/Genshin Impact Game/YuanShen.exe"
	cfg.ThirdTools = []string{"D:/Tools/a.exe"}
	cfg.Tokens = []KujiequToken{{Token: "t1", Devcode: "d1"}}
	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.GenshinPath != cfg.GenshinPath {
		t.Fatalf("GenshinPath = %q, want %q", got.GenshinPath, cfg.GenshinPath)
	}
	if len(got.ThirdTools) != 1 || got.ThirdTools[0] != "D:/Tools/a.exe" {
		t.Fatalf("ThirdTools = %v", got.ThirdTools)
	}
	if len(got.Tokens) != 1 || got.Tokens[0].Token != "t1" {
		t.Fatalf("Tokens = %v", got.Tokens)
	}
}

// TestSaveNilConfig 保存 nil 配置应报错而不是 panic
func TestSaveNilConfig(t *testing.T) {
	if err := tempStore(t).Save(nil); err == nil {
		t.Fatal("保存 nil 配置应返回错误")
	}
}

// TestSaveWithoutStorage 未设置存储后端时应报错
func TestSaveWithoutStorage(t *testing.T) {
	store := &Store{}
	if _, err := store.Load(); err == nil {
		t.Fatal("未设置存储后端时 Load 应返回错误")
	}
	if err := store.Save(&Config{}); err == nil {
		t.Fatal("未设置存储后端时 Save 应返回错误")
	}
}

// TestDefaultConfigIsIndependent 每次调用应返回独立实例, 避免调用方互相污染
func TestDefaultConfigIsIndependent(t *testing.T) {
	a, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	b, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	a.GenshinPath = "changed"
	if b.GenshinPath == "changed" {
		t.Fatal("DefaultConfig 返回了共享实例")
	}
}
