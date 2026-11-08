package kujiequ

import (
	"maps"
)

// 库街区角色信息全局缓存

var (
	// maxCache 缓存 map 中的最大条目数
	maxCache = 10

	// globalRoles token -> 角色列表 的缓存
	globalRoles = map[string][]RoleInfo{}
)

// AddGlobalRoles 缓存指定 token 的角色列表
//
// 缓存满时淘汰最早插入的条目
func AddGlobalRoles(token string, roles []RoleInfo) {
	if len(globalRoles) >= maxCache {
		for key := range maps.Keys(globalRoles) {
			delete(globalRoles, key)
			break
		}
	}
	globalRoles[token] = roles
}

// GetGlobalRoles 获取缓存的角色列表, 不存在时 ok 为 false
func GetGlobalRoles(token string) (roles []RoleInfo, ok bool) {
	roles, ok = globalRoles[token]
	if len(roles) == 0 {
		ok = false
	}
	return
}
