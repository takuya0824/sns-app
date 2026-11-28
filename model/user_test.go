package model

import (
	"strings"
	"testing"
)

func TestNormalizeDisplayName(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{"そのまま", "たろう", "たろう", true},
		{"前後の空白を取り除く", "  Taro \n", "Taro", true},
		{"空", "", "", false},
		{"空白だけ", "   ", "", false},
		{"30文字（上限ちょうど）", strings.Repeat("あ", 30), strings.Repeat("あ", 30), true},
		{"31文字", strings.Repeat("あ", 31), strings.Repeat("あ", 31), false},
		{"絵文字は1文字と数える", strings.Repeat("😀", 30), strings.Repeat("😀", 30), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := NormalizeDisplayName(tt.input)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("NormalizeDisplayName(%q) = (%q, %v), want (%q, %v)", tt.input, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
