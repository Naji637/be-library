package auth

import (
	"be-library/app/helper"
	"be-library/app/service/officer"
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Router(g *gin.RouterGroup, db *gorm.DB) {
	repository := NewRepository(db)
	repoOfficer := officer.NewRepository(db)
	service_ := NewService(repository, repoOfficer, db)
	route := g.Group("/auth")

	route.POST("/login", func(c *gin.Context) {
		var request RequestLogin
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		token, officer, err := service_.Login(request)
		if err != nil {
			if errors.Is(err, ErrorInvalidUsernamePassword) {
				c.JSON(403, gin.H{"error": err.Error()})
				return
			}
			c.JSON(500, gin.H{"error": "ups"})
			return
		}
		helper.SetSessionCookie(c, token)
		c.JSON(200, gin.H{"officer": officer})
	})
	route.POST("/logout", func(c *gin.Context) {
		err := service_.Logout(helper.SessionToken(c))
		if err != nil {
			c.JSON(500, gin.H{"error": "Gagal Mengakhiri Sesi"})
			return
		}
		helper.ClearSessionCookie(c)
		c.JSON(200, gin.H{"message": "Logged Out"})
	})
}

func ProtectedRouter(g *gin.RouterGroup, db *gorm.DB) {
	service_ := NewService(NewRepository(db), officer.NewRepository(db), db)
	g.GET("/me", func(c *gin.Context) {
		officer, err := service_.GetMe(helper.OfficerId(c))
		if err != nil {
			c.JSON(404, gin.H{"error": "Officer ID Tidak Ditemukan"})
			return
		}
		c.JSON(200, officer)
	})
}
