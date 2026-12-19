package main

import (
	"database/sql"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdtsync"
)

func newRouter(store *crdtsync.Store) *gin.Engine {
	router := gin.Default()

	router.GET("/residents", listResidentsJSON(store))
	router.GET("/residents/:id", getResidentJSON(store))

	router.POST("/sync/resident/:id", pushHandler(store))
	router.GET("/sync/resident/:id", pullHandler(store))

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
		rec, err := store.Get(context, context.Param("id"))
		switch {
		case errors.Is(err, sql.ErrNoRows):
			context.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		case err != nil:
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		default:
			context.Data(http.StatusOK, "application/octet-stream", rec.Payload)
		}
	}
}
