package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const claimsContextKey = "umoja.auth.claims"

func Authenticate(tokens *TokenManager) gin.HandlerFunc {
	return func(context *gin.Context) {
		header := context.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or invalid Authorization header",
			})
			return
		}

		claims, err := tokens.ParseAccess(parts[1])
		if err != nil {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired acccess token",
			})
			return
		}

		context.Set(claimsContextKey, claims)
		context.Next()
	}
}

func RequireRole(required Role) gin.HandlerFunc {
	return func(context *gin.Context) {
		claims, ok := CurrentClaims(context)
		if !ok || claims.Role != required {
			context.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "insufficient role",
			})
			return
		}
		context.Next()
	}
}

func RequireResidentID(paramName string) gin.HandlerFunc {
	return func(context *gin.Context) {
		claims, ok := CurrentClaims(context)
		if !ok || claims.Role != RoleResident {
			context.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "resident role required",
			})
			return
		}

		requestedID := context.Param(paramName)
		if claims.ResidentID == "" || claims.ResidentID != requestedID {
			context.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "cannot access another resident's data",
			})
			return
		}
		context.Next()
	}
}

func CurrentClaims(context *gin.Context) (*Claims, bool) {
	value, exists := context.Get(claimsContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := value.(*Claims)
	return claims, ok
}
