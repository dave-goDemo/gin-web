package middleware

import (
	"errors"
	"strings"

	"gin-web.github.com/pkg/app"
	"gin-web.github.com/pkg/errcode"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// stripBearer 去掉 token 前面可能存在的 "Bearer " 前缀（大小写不敏感）。
func stripBearer(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 7 && strings.EqualFold(s[:7], "Bearer ") {
		return strings.TrimSpace(s[7:])
	}
	return s
}

// extractToken 按优先级提取 token，兼容标准 Authorization: Bearer <token>
// 以及项目原有的 query/header token 传法（同样容忍 Bearer 前缀）。
func extractToken(c *gin.Context) string {
	if auth := c.GetHeader("Authorization"); auth != "" {
		parts := strings.SplitN(strings.TrimSpace(auth), " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return strings.TrimSpace(parts[1])
		}
	}
	if s, exist := c.GetQuery("token"); exist {
		return stripBearer(s)
	}
	return stripBearer(c.GetHeader("token"))
}

func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			ecode = errcode.Success
		)

		token := extractToken(c)

		if token == "" {
			ecode = errcode.InvalidParams
		} else {
			_, err := app.ParseToken(token)
			if err != nil {
				if errors.Is(err, jwt.ErrTokenExpired) {
					ecode = errcode.UnauthorizedTokenTimeout
				} else {
					ecode = errcode.UnauthorizedTokenError
				}
			}
		}

		if ecode != errcode.Success {
			response := app.NewResponse(c)
			response.ToErrorResponse(ecode)
			c.Abort()
			return
		}
		c.Next()
	}
}
