//go:build !android && !mobile

// 鸣潮页的界面状态及其与 service 的同步逻辑。
package main

import "wwtool/service"

// wuwaState 鸣潮 tab 的界面状态(添加表单与启动参数)
type wuwaState struct {
	addName        string // 别名
	addPath        string // 游戏目录
	addMultiple    bool   // 是否多服
	addOpen        bool   // 添加面板是否展开
	launchArgsOpen bool   // “启动参数”卡片是否展开(默认折叠)

	selected     string // 下拉框当前选中的游戏别名
	lastSelected string // 上次生效的选中项, 用于检测下拉框切换

	launchArgs string // 启动参数文本框内容(镜像 service 配置, 可自由编辑)
	krqlv      string // 资源档位下拉框当前选中的展示名
	// krqlvArgs 上次据以推导 krqlv 的参数串, 用于区分"改了文本框"和"点了下拉"
	krqlvArgs string

	processRunning bool // 游戏进程是否运行中(由后台轮询更新, 不要每帧去查)
}

// syncWuwaSelection 把下拉框的选中变化提交给 service
//
// mygo 在视图构建结束后才把点击结果写回绑定变量, 因此这里在下一帧开头处理。
// 若界面给了不存在的别名, 回退到上次有效选中项。
func (a *App) syncWuwaSelection() {
	st := &a.wuwa
	w := a.svc.Wuwa
	if st.selected == st.lastSelected {
		return
	}
	if st.selected == "" || w.IndexOf(st.selected) >= 0 {
		w.Select(st.selected)
		st.lastSelected = st.selected
		return
	}
	st.selected = st.lastSelected
}

// syncWuwaLaunchArgs 把启动参数编辑与档位下拉的变化同步进 service
//
// 文本框与下拉双向联动: 任一来源变化后都在下一帧开头统一提交,
// 而不是分散在视图构建过程中反复写 service。
func (a *App) syncWuwaLaunchArgs() {
	st := &a.wuwa
	w := a.svc.Wuwa
	w.SetLaunchArgs(st.launchArgs)

	levels := w.QualityLevels()
	want := qualityLabel(levels, w.Krqlv())
	switch {
	case st.krqlvArgs != st.launchArgs:
		// 参数串被编辑 => 下拉跟随参数串
		st.krqlvArgs = st.launchArgs
		st.krqlv = want
	case st.krqlv != want:
		// 下拉被点击 => 把新档位写回参数串
		if value := qualityValue(levels, st.krqlv); value != "" {
			w.SetKrqlv(value)
			st.launchArgs = w.LaunchArgs()
			st.krqlvArgs = st.launchArgs
		} else {
			// 非标准选项无法写回, 同步回推导值避免每帧反复触发
			st.krqlv = want
		}
	}
}

// qualityLabel 把 -krqlv 取值转成下拉展示名; 非标准取值原样返回
func qualityLabel(levels []service.QualityOption, value string) string {
	for _, lv := range levels {
		if lv.Value == value {
			return lv.Label
		}
	}
	return value
}

// qualityValue 把下拉展示名转回 -krqlv 取值; 非标准选项返回空串
func qualityValue(levels []service.QualityOption, label string) string {
	for _, lv := range levels {
		if lv.Label == label {
			return lv.Value
		}
	}
	return ""
}
