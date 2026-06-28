package middlewares

import (
	"authforge/internals/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc{
	return func (c *gin.Context)  {
		tokenstring:= c.GetHeader("Authorization")

		if tokenstring == "" {
			c.JSON(http.StatusUnauthorized,gin.H{
				"error":"missing token",
			})
			c.Abort()
			return
		}
		if !strings.HasPrefix(tokenstring, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header",
			})
			c.Abort()
			return
		}

		tokenstring = strings.TrimPrefix(tokenstring, "Bearer ")
		// fmt.Printf("TOKEN RECEIVED: %q\n", tokenstring)
		token, err := utils.ValidateToken(tokenstring)
		// fmt.Println("JWT ERROR:", err)
		if err != nil || !token.Valid {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})

			c.Abort()
			return
		}
		claims ,ok := token.Claims.(jwt.MapClaims)
		
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid claims",
			})
			c.Abort()
			return
		}
		userIdfloat ,ok:= claims["user_id"].(float64)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid userid",
			})
			c.Abort()
			return
		}
		c.Set("user_id", int64(userIdfloat))
		c.Set("email",claims["email"],)

		c.Next()
	}
}