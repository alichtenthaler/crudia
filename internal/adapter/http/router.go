package httpadapter

import (
	"net/http"

	"github.com/alichtenthaler/crudia/internal/adapter/http/v1"
	"github.com/alichtenthaler/crudia/internal/item"
	"github.com/gin-gonic/gin"
)

func NewRouter(svc *item.Service) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api")
	v1.RegisterRoutes(api.Group("/v1"), v1.NewItemHandler(svc))

	return router
}
