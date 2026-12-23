package setting

import (
	"os"
	"reflect"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// 敏感配置不允许明文写在 yaml 里，改由环境变量提供。
// 注意：viper 的 UnmarshalKey 不会应用 BindEnv/AutomaticEnv 对嵌套键的覆盖，
// 因此在 ReadSection 之后按节显式覆盖（热重载时同样会重新应用）。
func applyEnvOverrides(section string, v interface{}) {
	// global 包里的设置项本身是指针，main.go 传入 &global.Xxx 后是 **T；
	// 直接对结构体变量取地址则是 *T，两种层级都要兼容。
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return
	}

	set := func(field, envName string) {
		if val := os.Getenv(envName); val != "" {
			f := rv.FieldByName(field)
			if f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
				f.SetString(val)
			}
		}
	}

	switch section {
	case "Email":
		set("Password", "EMAIL_PASSWORD")
	case "JWT":
		set("Secret", "JWT_SECRET")
	case "Database":
		set("Password", "DATABASE_PASSWORD")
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
