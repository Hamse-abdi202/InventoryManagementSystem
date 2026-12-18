package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/invon/inventory/infra"
)

func Authenticate() gin.HandlerFunc {
	return authenticateWithSecret(infra.Configurations.AccessJwtTokenSecret, false)
}

func RefreshAuthenticate() gin.HandlerFunc {
	return authenticateWithSecret(infra.Configurations.RefreshJwtTokenSecret, true)
}

func authenticateWithSecret(secret string, refresh bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Missing or invalid authentication header", "is_success": false})
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized", "is_success": false})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized", "is_success": false})
			return
		}
		isRefresh, _ := claims["isRefreshToken"].(bool)
		if isRefresh != refresh {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized", "is_success": false})
			return
		}
		c.Set("email", claims["sub"])
		c.Set("role", claims["role"])
		c.Set("userId", claims["userId"])
		c.Next()
	}
}
