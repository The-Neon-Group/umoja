package main

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/web/dto"
)

func newRouter(store crdtsync.Store) *gin.Engine {
	router := gin.Default()

	router.GET("/residents", dto.GetResidents)
	router.GET("/residents/:id", dto.GetResidentByID)
	router.POST("/residents", dto.CreateResident)

	router.POST("/sync/resident/:id", pushHandler(&store))
	router.GET("/sync/resident/:id", pullHandler(&store))

	return router
}

func pushHandler(store *crdtsync.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

			return
		}
		merged, err := store.Merge(c, c.Param("id"), body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Data(http.StatusOK, "application/octet-stream", merged.Payload)
	}
}

func pullHandler(store *crdtsync.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		rec, err := store.Get(c, c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Data(http.StatusOK, "application/octet-stream", rec.Payload)
	}
}
