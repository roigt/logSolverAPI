package internal

import (
	"github.com/gin-gonic/gin"
)

func respond(c *gin.Context, data interface{}, status int) {
	if data == nil {
		c.Status(status)
		return
	}

	c.JSON(status, data)
}

func decode(c *gin.Context, v interface{}) error {
	return c.ShouldBindJSON(v)
}
