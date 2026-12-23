package setting

import (
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// 敏感配置不允许明文写在 yaml 里，改由环境变量提供。
// 注意：viper 的 UnmarshalKey 不会应用 BindEnv/AutomaticEnv 对嵌套键的覆盖，
// 因此在 ReadSection 之后按节显式覆盖（热重载时同样会重新应用）。
func applyEnvOverrides(section string, v interface{}) {
	switch section {
	case "Email":
		if s, ok := v.(*EmailSettingS); ok {
			if val := os.Getenv("EMAIL_PASSWORD"); val != "" {
				s.Password = val
			}
		}
	case "JWT":
		if s, ok := v.(*JWTSettingS); ok {
			if val := os.Getenv("JWT_SECRET"); val != "" {
				s.Secret = val
			}
		}
	case "Database":
		if s, ok := v.(*DatabaseSettingS); ok {
			if val := os.Getenv("DATABASE_PASSWORD"); val != "" {
				s.Password = val
			}
		}
	}
}

type Setting struct {
	vp *viper.Viper
}

func NewSetting(configs ...string) (*Setting, error) {
	vp := viper.New()
	vp.SetConfigName("config")
	for _, config := range configs {
		if config != "" {
			vp.AddConfigPath(config)
		}
	}
	vp.SetConfigType("yaml")
	err := vp.ReadInConfig()
	if err != nil {
		return nil, err
	}

	s := &Setting{vp}
	s.WatchSettingChange()
	return s, nil
}

func (s *Setting) WatchSettingChange() {
	go func() {
		s.vp.WatchConfig()
		s.vp.OnConfigChange(func(in fsnotify.Event) {
			_ = s.ReloadAllSection()
		})
	}()
}
