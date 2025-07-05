package middleware

import (
	"github.com/gin-gonic/gin"
)

func Language() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		if lang == "" {
			if q := c.Query("lang"); q != "" {
				lang = q
			} else {
				lang = "en"
			}
		}
		c.Set("lang", lang)
		c.Next()
	}
}
