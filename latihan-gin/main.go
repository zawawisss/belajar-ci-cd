package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Document struct {
	ID    string `json:"id"`
	Judul string `json:"judul"`
	Tahun int    `json:"tahun"`
}

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

var dok = []Document{}

func sendSuccess(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func sendError(c *gin.Context, code int, message string, err error) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    code,
		Message: message,
		Error:   err,
	})
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "halo"})
	})

	r.Run(":8084")
}
