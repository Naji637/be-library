package officer

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Router(g *gin.RouterGroup, db *gorm.DB) {
	repository := NewRepository(db)
	service_ := NewService(repository)
	route := g.Group("/officers")

	route.GET("", func(c *gin.Context) {
		officers := service_.GetAllOfficer()
		c.JSON(200, officers)
	})
	route.POST("", func(c *gin.Context) {
		var request RequestOfficer
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		err := service_.CreateOfficer(request)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, gin.H{"message": "Created"})
	})
	route.PUT("/:id", func(c *gin.Context) {
		id := c.Param("id")
		var request RequestUpdateOfficer
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		err := service_.UpdateOfficer(id, request)
		if err != nil {
			c.JSON(500, gin.H{"error": "ups"})
			return
		}
		c.JSON(204, gin.H{"message": "Updated"})
	})
	route.DELETE("/:id", func(c *gin.Context) {
		id := c.Param("id")
		err := service_.DeleteOfficer(id)
		if err != nil {
			c.JSON(500, gin.H{"error": "ups"})
			return
		}
		c.JSON(200, gin.H{"message": "Deleted"})
	})
	route.PUT("/password/:id", func(c *gin.Context) {
		id := c.Param("id")
		var request RequestUpdatePassword
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		err := service_.UpdatePassword(id, request)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Updated"})
	})
}
