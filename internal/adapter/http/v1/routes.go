package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(group *gin.RouterGroup, handler *ItemHandler) {
	items := group.Group("/items")
	{
		items.POST("", handler.Create)
		items.GET("", handler.List)
		items.GET("/:id", handler.Get)
		items.PUT("/:id", handler.Update)
		items.DELETE("/:id", handler.Delete)
	}
}
