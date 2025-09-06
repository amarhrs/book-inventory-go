package middleware

import (
	"book-inventory/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthValid(c *gin.Context) {
	tokenString, err := c.Cookie("auth_token")
	if err != nil || tokenString == "" {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title":   "Login",
			"message": "Token missing or expired",
		})
		c.Abort()
		return
	}

	// Parse token
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		// Validasi signing method
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(models.SECRET), nil
	})

	if err != nil || !token.Valid {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title":   "Login",
			"message": "Token is invalid or expired",
		})
		c.Abort()
		return
	}

	// simpan username di context
	c.Set("username", claims.Subject)

	// Token valid, lanjut
	c.Next()
}
