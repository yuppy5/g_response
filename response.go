package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var (
	NilDataMap = make(map[string]interface{})
)

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Data: data,
		Msg:  "success",
	})
}

func FailWithMessage(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: code,
		Data: nil,
		Msg:  msg,
	})
}

func FailWithMsgAndData(c *gin.Context, code int, msg string, data interface{}) {
	if data == nil {
		data = NilDataMap
	}

	c.JSON(http.StatusOK, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}
