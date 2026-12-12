package services

import (
	"testing"

	"go.laravel.com/config"
)

func TestDemoSettings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		vars    map[string]string
		enabled bool
		minutes int
		valid   bool
	}{
		{"未設定", map[string]string{}, false, 60, true},
		{"空值視同未設定", map[string]string{"FLOWERP_DEMO_MODE": "", "FLOWERP_DEMO_RESET_MINUTES": " "}, false, 60, true},
		{"開啟並自訂間隔", map[string]string{"FLOWERP_DEMO_MODE": "true", "FLOWERP_DEMO_RESET_MINUTES": "30"}, true, 30, true},
		{"間隔超出範圍", map[string]string{"FLOWERP_DEMO_RESET_MINUTES": "0"}, false, 60, false},
		{"模式值無效", map[string]string{"FLOWERP_DEMO_MODE": "maybe"}, false, 60, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := config.NewEnv(tc.vars)
			demo := New(env, nil).Demo
			if demo.Enabled != tc.enabled || demo.ResetMinutes != tc.minutes || (env.Err() == nil) != tc.valid {
				t.Fatalf("結果 = %+v，錯誤 = %v", demo, env.Err())
			}
		})
	}
}

func TestValidateDemoPassword(t *testing.T) {
	for password, valid := range map[string]bool{"": false, "   ": false, "short": false, "twelve-chars": true, "密碼密碼密碼密碼密碼密碼": true} {
		if (ValidateDemoPassword(password) == nil) != valid {
			t.Fatalf("%q 的判定不符", password)
		}
	}
}
