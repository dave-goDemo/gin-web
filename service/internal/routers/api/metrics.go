package api

import "github.com/gin-gonic/gin"

func Expvar(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	
}
