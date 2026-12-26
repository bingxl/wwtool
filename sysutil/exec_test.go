package sysutil

import (
	"slices"
	"testing"
)

// TestSplitArgs 启动参数字符串的切分规则
func TestSplitArgs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"空串", "", nil},
		{"只有空白", "  \t \n ", nil},
		{"单个参数", "-krqlv=hd", []string{"-krqlv=hd"}},
		{"多个参数与多余空白", "  -krqlv=hd \t -windowed  -dx11 ", []string{"-krqlv=hd", "-windowed", "-dx11"}},
		{"双引号包裹空格", `-log="C:\Program Files\WuWa\log.txt"`, []string{`-log=C:\Program Files\WuWa\log.txt`}},
		{"单引号包裹空格", `-log='C:\Program Files\WuWa\log.txt'`, []string{`-log=C:\Program Files\WuWa\log.txt`}},
		{"引号只包裹参数的一部分", `-path="C:\Program Files" -krqlv=hd`, []string{`-path=C:\Program Files`, "-krqlv=hd"}},
		{"空参数", `-name="" -krqlv=hd`, []string{`-name=`, "-krqlv=hd"}},
		{"转义引号", `-name=\"foo\"`, []string{`-name="foo"`}},
		{"反斜杠后非引号时保留", `-p=C:\Games\WuWa -krqlv=hd`, []string{`-p=C:\Games\WuWa`, "-krqlv=hd"}},
		{"中文参数", `-foo=中文 值`, []string{"-foo=中文", "值"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SplitArgs(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("SplitArgs(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
