package helper

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

const CookieName = "session"

func cookieSecure() bool {
	return os.Getenv("COOKIE_SECURE") == "true"
}

func sameSite() http.SameSite {
	if cookieSecure() {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

func cookieDomain() string {
	return os.Getenv("COOKIE_DOMAIN")
}

//belum dijelasin cookie/middleware/session

func SetSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(sameSite())
	c.SetCookie(CookieName, token, SessionMaxAge(), "/", cookieDomain(), cookieSecure(), true)
}

func SessionToken(c *gin.Context) string {
	cookie, err := c.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return cookie
}

func ClearSessionCookie(c *gin.Context) {
	c.SetSameSite(sameSite())
	c.SetCookie(CookieName, "", -1, "/", cookieDomain(), cookieSecure(), true)
}
