package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
)

// TranslatorKey 是翻译器在 gin.Context 中的存储键，与 app.BindAndValid 保持一致。
const TranslatorKey = "trans"

func Translations() gin.HandlerFunc {
	// 翻译器与校验翻译只需在启动期初始化一次，避免每请求重复构造与注册。
	uni := ut.New(en.New(), en.New(), zh.New())
	enTrans, _ := uni.GetTranslator("en")
	zhTrans, _ := uni.GetTranslator("zh")

	v, ok := binding.Validator.Engine().(*validator.Validate)
	if ok {
		_ = en_translations.RegisterDefaultTranslations(v, enTrans)
		_ = zh_translations.RegisterDefaultTranslations(v, zhTrans)
	}

	return func(c *gin.Context) {
		locale := c.GetHeader("locale")
		trans, found := uni.GetTranslator(locale)
		if !found {
			trans = zhTrans // 默认中文
		}
		c.Set(TranslatorKey, trans)
		c.Next()
	}
}
