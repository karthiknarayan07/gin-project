package handler

import (
	"net/http"

	"gin-project/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors attached to the context
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			zap.L().Error("Request failed",
				zap.String("path", c.Request.URL.Path),
				zap.Error(err.Err),
			)

			// If response was not already written
			if !c.Writer.Written() {
				response.Error(c, http.StatusInternalServerError, "Internal Server Error")
			}
		}
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				zap.L().Error("Panic recovered", zap.Any("error", err))
				response.Error(c, http.StatusInternalServerError, "Internal Server Error")
				c.Abort()
			}
		}()
		c.Next()
	}
}
