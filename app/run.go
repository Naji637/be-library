package app

import (
	"be-library/app/db"
	"be-library/app/helper"
	"be-library/app/service/auth"
	"be-library/app/service/book"
	"be-library/app/service/borrowing"
	"be-library/app/service/category"
	"be-library/app/service/condition"
	"be-library/app/service/fine"
	"be-library/app/service/member"
	"be-library/app/service/member_classification"
	"be-library/app/service/officer"
	"be-library/app/service/shelf"
	"fmt"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func allowedOrigins() []string {
	if v := os.Getenv("FRONT_END_ORIGIN"); v != "" {
		return strings.Split(v, ",")
	}
	return []string{}
}

func Run() {
	db_ := db.Connection()
	router := gin.Default()
	router.SetTrustedProxies(nil)
	config := cors.DefaultConfig()
	config.AllowOrigins = allowedOrigins()
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Authorization", "Content-Type"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	router.Use(cors.New(config))
	api := router.Group("/api")
	protected := api.Group("")
	protected.Use(helper.AuthMiddleware(db_))
	category.Router(protected, db_)
	book.Router(protected, db_)
	condition.Router(protected, db_)
	member.Router(protected, db_)
	shelf.Router(protected, db_)
	officer.Router(protected, db_)
	borrowing.Router(protected, db_)
	member_classification.Router(protected, db_)
	fine.Router(protected, db_)
	auth.Router(api, db_)
	auth.ProtectedRouter(protected, db_)
	//import your service in here...
	port := "8080"
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}
	router.Run(fmt.Sprintf(":%v", port))
}
