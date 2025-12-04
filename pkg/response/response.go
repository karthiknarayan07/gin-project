package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message *string     `json:"message"`
	Data    interface{} `json:"data"`
	Error   *string     `json:"error"`
	Meta    interface{} `json:"meta,omitempty"`
}

func Success(c *gin.Context, data interface{}, message string) {
	msg := &message
	if message == "" {
		msg = nil
	}
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: msg,
		Data:    data,
		Error:   nil,
	})
}

func Created(c *gin.Context, data interface{}, message string) {
	msg := &message
	if message == "" {
		msg = nil
	}
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: msg,
		Data:    data,
		Error:   nil,
	})
}

func Error(c *gin.Context, status int, err string) {
	c.JSON(status, Response{
		Success: false,
		Message: nil,
		Data:    nil,
		Error:   &err,
	})
}

func ErrorWithMeta(c *gin.Context, status int, err string, meta interface{}) {
	c.JSON(status, Response{
		Success: false,
		Message: nil,
		Data:    nil,
		Error:   &err,
		Meta:    meta,
	})
}
