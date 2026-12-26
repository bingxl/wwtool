package kurobbs_test

import (
	"log/slog"
	"os"
	"strconv"
	"testing"

	"wwtool/kurobbs"
)

// 需要设置环境变量 k_token k_devcode, k_roleID, k_userID, k_serverID, k_gameID。
// 未设置时跳过(这些是依赖线上凭据的集成测试)。
func getKujiequ(t *testing.T) *kurobbs.Client {
	t.Helper()
	envToken := os.Getenv("k_token")
	envDevcode := os.Getenv("k_devcode")
	if envToken == "" || envDevcode == "" {
		t.Skip("请设置环境变量 k_token 与 k_devcode")
	}

	token := kurobbs.Token{Token: envToken, Devcode: envDevcode}
	headers := map[string]string{
		"ip":          "192.168.100.133",
		"version":     "2.2.5",
		"versioncode": "2250",
		"distinct_id": "da0b5c51-4627-4ea6-8c54-7ddce5cb6c31",
		"model":       "Redmi K30",
		"user-agent":  "okhttp/3.11.0",
	}
	return kurobbs.NewClient(token, headers)
}

func getRole(t *testing.T) kurobbs.RoleInfo {
	t.Helper()
	gameID, err := strconv.Atoi(os.Getenv("k_gameID"))
	if err != nil {
		t.Skip("请设置环境变量 k_gameID")
	}

	return kurobbs.RoleInfo{
		GameID:     gameID,
		RoleID:     os.Getenv("k_roleID"),
		RoleName:   "bing",
		UserID:     os.Getenv("k_userID"),
		ServerID:   os.Getenv("k_serverID"),
		ServerName: "鸣潮",
	}
}

// 显示log信息 go test -v -run ^TestKujiequ_GetWidget$ wwtool/kurobbs
func TestKujiequ_GetWidget(t *testing.T) {
	role := getRole(t)
	t.Log("getRole return ", role)

	t.Run(role.RoleName, func(t *testing.T) {
		client := getKujiequ(t)
		got, err := client.GetWidget(role)
		if err != nil {
			t.Fatalf("GetWidget() failed: %v", err)
		}
		if got.UserID == 0 {
			t.Error("got userId is 0")
		}
		slog.Info("GetWidget return value", "value", got)
	})
}

// 显示log信息 go test -v -run ^TestKujiequ_GetAllWidgets$ wwtool/kurobbs
func TestKujiequ_GetAllWidgets(t *testing.T) {
	client := getKujiequ(t)
	got, err := client.GetAllWidgets()
	if err != nil {
		t.Fatalf("GetAllWidgets() failed: %v", err)
	}
	t.Log("get widgets", got)
}
