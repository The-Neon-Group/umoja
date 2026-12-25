package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func corsMiddleware() gin.HandlerFunc {
	defaultOrigins := "http://localhost:5173,http://localhost:8081,http://localhost:19006"

	return func(context *gin.Context) {
		origin := context.GetHeader("Origin")
		if origin == "" {
			context.Next()
			return
		}

		raw := os.Getenv("CORS_ORIGINS")
		if raw == "" {
			raw = defaultOrigins
		}

		allowed := false
		for _, candidate := range strings.Split(raw, ",") {
			if strings.TrimSpace(candidate) == origin {
				allowed = true
				break
			}
		}

		if allowed {
			context.Header("Access-Control-Allow-Origin", origin)
			context.Header("Vary", "Origin")
			context.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			context.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}

		if context.Request.Method == http.MethodOptions {
			context.AbortWithStatus(http.StatusNoContent)
			return
		}

		context.Next()
	}
}
