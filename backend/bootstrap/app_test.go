package bootstrap

import (
	"slices"
	"testing"

	"go.laravel.com/config"
)

func TestTrustedProxies(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want        []string
		valid       bool
	}{
		{"未設定", "", nil, true},
		{"網段與位址", " 172.16.0.0/12 , 10.0.0.5 ,", []string{"172.16.0.0/12", "10.0.0.5"}, true},
		{"拒絕萬用", "*", nil, false},
		{"拒絕無效值", "172.16.0.0/12,not-an-ip", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := config.NewEnv(map[string]string{"TRUSTED_PROXIES": tc.value})
			got := trustedProxies(env)
			if !slices.Equal(got, tc.want) || (env.Err() == nil) != tc.valid {
				t.Fatalf("結果 = %v，錯誤 = %v", got, env.Err())
			}
		})
	}
}
