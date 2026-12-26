// 配置持久化回归测试。
//
// Android 上切后台、被系统回收都不会触发 mygo 的 OnQuit, 所以修改配置的交互
// 必须当场写盘。这里直接读回临时配置文件验证, 而不是只看内存状态。

package main

import (
	"path/filepath"
	"testing"

	"wwtool/model"
	"wwtool/service"
)

// newPersistTestApp 返回 app 与它使用的 store, 便于读回落盘结果
func newPersistTestApp(t *testing.T) (*App, *model.Store) {
	t.Helper()
	cfg, err := model.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig: %v", err)
	}
	store := model.NewStore(model.FileStorage{
		Path: filepath.Join(t.TempDir(), "config.yaml"),
	})
	return NewApp(service.New(store, cfg)), store
}

// TestAddTokenPersistsImmediately 添加 token 与 devcode 后不依赖退出就应可重新加载
func TestAddTokenPersistsImmediately(t *testing.T) {
	app, store := newPersistTestApp(t)

	app.kujiequ.addToken = "tk-1"
	app.kujiequ.addDevcode = "dv-1"
	app.addKujiequToken()

	got, err := store.Load()
	if err != nil {
		t.Fatalf("读回配置失败: %v", err)
	}
	if len(got.Tokens) != 1 {
		t.Fatalf("落盘 token 数量 = %d, 期望 1; 配置=%+v", len(got.Tokens), got.Tokens)
	}
	if got.Tokens[0].Token != "tk-1" || got.Tokens[0].Devcode != "dv-1" {
		t.Fatalf("落盘内容 = %+v, 期望 token=tk-1 devcode=dv-1", got.Tokens[0])
	}
}

// TestDeleteTokenPersistsImmediately 删除 token 同样立即写盘
func TestDeleteTokenPersistsImmediately(t *testing.T) {
	app, store := newPersistTestApp(t)

	app.kujiequ.addToken = "tk-1"
	app.kujiequ.addDevcode = "dv-1"
	app.addKujiequToken()
	app.deleteKujiequToken()

	got, err := store.Load()
	if err != nil {
		t.Fatalf("读回配置失败: %v", err)
	}
	if len(got.Tokens) != 0 {
		t.Fatalf("删除后落盘 token 数量 = %d, 期望 0; 配置=%+v", len(got.Tokens), got.Tokens)
	}
}
