package handler

import (
	"videoBackend/internal/bootstrap"
	"videoBackend/internal/response"

	"github.com/gin-gonic/gin"
)

func Health(app *bootstrap.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Success(c, gin.H{
			"name":    app.Config.App.Name,
			"status":  "ok",
			"mysql":   app.DB != nil,
			"version": "bootstrap-v1",
		})
	}
}
