package middleware

import (
	"fmt"
	"time"

	"gin-web.github.com/global"
	"gin-web.github.com/pkg/app"
	"gin-web.github.com/pkg/email"
	"gin-web.github.com/pkg/errcode"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				global.Logger.WithCallersFrames().Errorf(c, "panic recover err: %v", err)

				err := email.Send(
					global.EmailSetting.To,
					fmt.Sprintf("异常抛出，发生时间: %d", time.Now().Unix()),
					fmt.Sprintf("错误信息: %v", err),
				)

				if err != nil {
					global.Logger.WithCallersFrames().Errorf(c, "panic recover err: %v", err)
				}

				app.NewResponse(c).ToErrorResponse(errcode.ServerError)
				c.Abort()
			}
		}()
		c.Next()
	}
}
