package utils

import (
	"github.com/gin-gonic/gin"
)

func SuccessReponse(ctx *gin.Context, statusCode int, message string, data interface{}) {
	ctx.JSON(statusCode, gin.H{
		"message": message,
		"success": true,
		"data":    data,
	})
}

func ErrorResponse(ctx *gin.Context, statusCode int, message string, data interface{}) {
	ctx.JSON(statusCode, gin.H{
		"message": message,
		"success": false,
		"data":    data,
	})
}
