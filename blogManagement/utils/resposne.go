package utils

import (
	"blogManagement/constants"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SuccessResponse(context *gin.Context, code int, message string, data interface{}) {
	context.JSON(code, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func SuccessWithData(context *gin.Context, data interface{}) {
	context.JSON(http.StatusOK, Response{
		Code:    constants.Success.Code,
		Message: constants.Success.Message,
		Data:    data,
	})
}

func ErrorResponse(context *gin.Context, code int, message string) {

	context.JSON(code, Response{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}
