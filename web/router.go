package main

import (
	"database/sql"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/internal/auth"
)

func newRouter(store *crdtsync.Store, service *auth.Service) *gin.Engine {
	router := gin.Default()
	router.Use(corsMiddleware())

	authHandlers := newAuthHandler(service)

	// Public authentication routes
	router.POST("/auth/register", authHandlers.register)
	router.POST("auth/login", authHandlers.login)
	router.POST("/auth/refresh", authHandlers.refresh)

	// Admin routes: JWT valid and role == "admin"
	admin := router.Group("/admin")
	admin.Use(
		auth.Authenticate(service.Tokens),
		auth.RequireRole(auth.RoleAdmin),
	)
	{
		admin.GET("/residents", listResidentsJSON(store))
		admin.GET("/residents/:id", getResidentJSON(store))
		admin.GET("/accounts", authHandlers.listAccounts)
	}

	// Resident routes: JWT valid, role == "resident", and ownership checked
	resident := router.Group("/resident")
	resident.Use(
		auth.Authenticate(service.Tokens),
		auth.RequireRole(auth.RoleResident),
	)
	{
		resident.GET("/me", authHandlers.me)
		resident.POST("/sync/:id", auth.RequireResidentID("id"), pushHandler(store))
		resident.GET("/sync/:id", auth.RequireResidentID("id"), pullHandler(store))
	}

	return router
}

func pushHandler(store *crdtsync.Store) gin.HandlerFunc {
	return func(context *gin.Context) {
		body, err := io.ReadAll(context.Request.Body)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		merged, err := store.Merge(context, context.Param("id"), body)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		context.Data(http.StatusOK, "application/octet-stream", merged.Payload)
	}
}

func pullHandler(store *crdtsync.Store) gin.HandlerFunc {
	return func(context *gin.Context) {
		record, err := store.Get(context, context.Param("id"))
		switch {
		case errors.Is(err, sql.ErrNoRows):
			context.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		case err != nil:
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		default:
			context.Data(http.StatusOK, "application/octet-stream", record.Payload)
		}
	}
}
