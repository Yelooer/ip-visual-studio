package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func JSON(c *gin.Context, httpStatus int, code int, msg string, data interface{}) {
	c.JSON(httpStatus, Envelope{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

func Success(c *gin.Context, data interface{}) {
	JSON(c, http.StatusOK, http.StatusOK, "success", data)
}

func BadRequest(c *gin.Context, msg string, data interface{}) {
	JSON(c, http.StatusBadRequest, http.StatusBadRequest, msg, data)
	c.Abort()
}

func InternalError(c *gin.Context, msg string, data interface{}) {
	JSON(c, http.StatusInternalServerError, http.StatusInternalServerError, msg, data)
	c.Abort()
}
