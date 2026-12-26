// 视图测试的公共装配(桌面与手机两套视图测试共用)。

package main

import (
	"path/filepath"
	"testing"

	"wwtool/model"
	"wwtool/service"
)

// setupTestApp 创建测试用的 App(使用临时配置文件, 不依赖真实环境)
func setupTestApp(t *testing.T) *App {
	t.Helper()
	cfg, err := model.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	store := model.NewStore(model.FileStorage{
		Path: filepath.Join(t.TempDir(), "config.yaml"),
	})
	return NewApp(service.New(store, cfg))
}
