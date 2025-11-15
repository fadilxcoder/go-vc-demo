package config

import (
	"myapp/offer"
	"myapp/user"

	"github.com/gin-gonic/gin"
)

func SetupRouter(userHandler *user.Handler, offerHandler *offer.Handler) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	userGroup := router.Group("/users")
	{
		userGroup.POST("", userHandler.Create)
		userGroup.GET("", userHandler.GetAll)
		userGroup.GET("/:id", userHandler.GetByID)
		userGroup.PUT("/:id", userHandler.Update)
		userGroup.DELETE("/:id", userHandler.Delete)
		userGroup.GET("/:id/offers", offerHandler.GetByUserID)
	}

	offerGroup := router.Group("/offers")
	{
		offerGroup.POST("", offerHandler.Create)
		offerGroup.GET("", offerHandler.GetAll)
		offerGroup.GET("/:id", offerHandler.GetByID)
		offerGroup.PUT("/:id", offerHandler.Update)
		offerGroup.DELETE("/:id", offerHandler.Delete)
	}

	return router
}
