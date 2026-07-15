package middleware

import (
	"net/http"
	"strings"

	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, dto.APIResponse{
				Success: false,
				Message: "Authorization header is missing.",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, dto.APIResponse{
				Success: false,
				Message: "Authorization header format must be Bearer {token}.",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := utils.VerifyJWT(tokenString, cfg.JWTAccessSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, dto.APIResponse{
				Success: false,
				Message: "Invalid or expired access token.",
				Errors:  []string{err.Error()},
			})
			c.Abort()
			return
		}

		// Store user details in the context
		c.Set("user_uuid", claims.UserUUID)
		c.Set("user_email", claims.Email)
		c.Set("user_phone", claims.PhoneNumber)
		c.Set("user_name", claims.FullName)

		c.Next()
	}
}
