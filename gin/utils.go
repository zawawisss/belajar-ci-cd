package main

import "github.com/gin-gonic/gin"

func sendSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Code:    statusCode,
		Message: message,
		Data:    data,
	})
}

func sendError(c *gin.Context, statusCode int, message string, err interface{}) {
	c.JSON(statusCode, Response{
		Code:    statusCode,
		Message: message,
		Error:   err,
	})
}
