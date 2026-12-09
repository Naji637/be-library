package helper

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := SessionToken(c)
		if token == "" {
			c.AbortWithStatusJSON(403, gin.H{"error": "Silahkan Login Terlebih Dahulu"})
		}
		session, err := FindSession(db, token)
		if err != nil {
			ClearSessionCookie(c)
			c.AbortWithStatusJSON(403, gin.H{"error": "Sesi Tidak Valid Atau Sudah Berakhir"})
		}
		c.Set("officer_id", session.OfficerId)
		c.Next()
	}
}
