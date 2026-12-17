package borrowing

import (
	"be-library/app/service/book"
	"be-library/app/service/book_hub"
	"be-library/app/service/member"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Router(g *gin.RouterGroup, db *gorm.DB) {
	repository := NewRepository(db)
	memberRepo := member.NewRepository(db)
	bookHubRepo := book_hub.NewRepository(db)
	bookRepo := book.NewRepository(db)
	service_ := NewService(repository, memberRepo, bookHubRepo, bookRepo)
	route := g.Group("/borrowings")

	// route.GET("", func(c *gin.Context) {
	// 	borrowings := service_.GetAllBorrowing()
	// 	c.JSON(200, borrowings)
	// })

	route.POST("", func(c *gin.Context) {
		var request RequestBorrowing
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		officerId, _ := c.Get("officer_id")
		err := service_.CreateBorrowing(request, officerId.(string))
		// fmt.Println(err)
		if err != nil {
			// fmt.Println(err)
			if IsRuleError(err) {
				c.JSON(400, gin.H{"error": err.Error()})
				return
			}
			c.JSON(500, gin.H{"error": "ups"})
			return
		}
		c.JSON(201, gin.H{"message": "Created"})
	})

	route.GET("/:membership-number", func(c *gin.Context) {
		membershipNumber := c.Param("membership-number")
		borrowing, err := service_.GetBorrowingsByMembershipNumber(membershipNumber)
		if err != nil {
			c.JSON(500, gin.H{"message": "ups"})
			return
		}
		c.JSON(200, borrowing)

	})
	route.PUT("", func(c *gin.Context) {
		var request RequestReturnBorrowing
		log.Println(request)
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(400, gin.H{"message": err.Error()})
			return
		}
		officerId, _ := c.Get("officer_id")
		message, err := service_.ReturnBorrowing(request, officerId.(string))
		if err != nil {
			c.JSON(500, gin.H{"message": "ups"})
			return
		}
		c.JSON(201, gin.H{
			"message": "updated",
			"warning": message,
		})

	})
	route.GET("/search", func(c *gin.Context) {
		barcode := c.Query("barcode")
		book, err := service_.GetBookByBarcode(barcode)
		if err != nil {
			c.JSON(500, gin.H{"error": "ups"})
			return
		}
		c.JSON(200, book)
	})
}
