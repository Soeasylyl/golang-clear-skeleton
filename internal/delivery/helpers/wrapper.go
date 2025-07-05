package helpers

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/i18n"
	"net/http"
)

// Data wraps any payload in a "data" key
func Data(c *gin.Context, status int, payload any) {
	c.JSON(status, gin.H{
		"data": payload,
	})
}

func Error(c *gin.Context, status int, key string) {
	lang, _ := c.Get("lang")
	msg := i18n.Get(lang.(string), key)
	c.JSON(status, gin.H{
		"error": msg,
	})
}

func ValidationErrors(c *gin.Context, errs map[string]string) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"errors": errs,
	})
}
