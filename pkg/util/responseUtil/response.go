package responseUtil

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResponseData 定义请求泛型
type ResponseData struct {
	Code ResCode     `json:"code"`
	Msg  interface{} `json:"message"`
	Data interface{} `json:"data,omitempty"` // omitempty 字段为空的时候 不会展示字段
}

func ResponseError(c *gin.Context, code ResCode) {
	rd := &ResponseData{
		Code: code,
		Msg:  code.Msg(),
		Data: nil,
	}
	c.JSON(http.StatusOK, rd)
}

func ResponseErrorMsg(c *gin.Context, code ResCode, msg interface{}) {
	rd := &ResponseData{
		Code: code,
		Msg:  msg,
		Data: nil,
	}
	c.JSON(http.StatusOK, rd)
}

func ResponseSuccess(c *gin.Context, data interface{}) {
	rd := &ResponseData{
		Code: CODE_SUCCESS,
		Msg:  CODE_SUCCESS.Msg(),
		Data: data,
	}
	c.JSON(http.StatusOK, rd)
}

func ResponseSuccessMsg(c *gin.Context, data interface{}, msg interface{}) {
	rd := &ResponseData{
		Code: CODE_SUCCESS,
		Msg:  msg,
		Data: data,
	}
	c.JSON(http.StatusOK, rd)
}
