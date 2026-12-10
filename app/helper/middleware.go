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
			return
		}
		session, err := FindSession(db, token)
		if err != nil {
			ClearSessionCookie(c)
			c.AbortWithStatusJSON(403, gin.H{"error": "Sesi Tidak Valid Atau Sudah Berakhir"})
			return
		}
		c.Set("officer_id", session.OfficerId)
		c.Next()
	}
}
func OfficerId(c *gin.Context) string {
	id, _ := c.Get("officer_id")
	if value, ok := id.(string); ok {
		return value
	}
	return ""
}
