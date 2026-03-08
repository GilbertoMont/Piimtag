package middleware

import (
	"strings"

	"Vet-Unificado/internal/mobile/services"
	"Vet-Unificado/internal/mobile/utils"

	"github.com/gin-gonic/gin"
)

func MobileAuth(tokenService *services.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Fail(c, 401, "No autorizado", "MISSING_AUTH_HEADER", "Falta el header Authorization")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			utils.Fail(c, 401, "No autorizado", "INVALID_AUTH_FORMAT", "Formato esperado: Bearer <token>")
			c.Abort()
			return
		}

		claims, err := tokenService.ValidateAccessToken(parts[1])
		if err != nil {
			utils.Fail(c, 401, "Token inválido o expirado", "INVALID_TOKEN", err.Error())
			c.Abort()
			return
		}

		if claims.Role != "Cliente" {
			utils.Fail(c, 403, "Acceso denegado", "INVALID_ROLE", "Solo clientes pueden usar la app móvil")
			c.Abort()
			return
		}

		c.Set("mobile_user_email", claims.Email)
		c.Set("mobile_user_role", claims.Role)

		c.Next()
	}
}
