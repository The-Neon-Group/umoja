package main

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/web/dto"
)

func getResidentJSON(store *crdtsync.Store) gin.HandlerFunc {
	return func(context *gin.Context) {
		rec, err := store.Get(context, context.Param("id"))
		if errors.Is(err, sql.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		doc, err := crdt.LoadResidentDoc(rec.Payload)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		fields, err := doc.AsMap()
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		context.JSON(http.StatusOK, fields)
	}
}

func listResidentsJSON(store *crdtsync.Store) gin.HandlerFunc {
	return func(context *gin.Context) {
		docs, err := store.List(context)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		out := make([]dto.Resident, 0, len(docs))
		for _, doc := range docs {
			resident, err := docToResident(doc)
			if err != nil {
				context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			out = append(out, resident)
		}
		context.JSON(http.StatusOK, out)
	}
}

func docToResident(doc *crdt.ResidentDoc) (dto.Resident, error) {
	fields, err := doc.AsMap()
	if err != nil {
		return dto.Resident{}, err
	}
	var resident dto.Resident
	resident.ID, _ = fields["id"].(string)
	resident.Name, _ = fields["name"].(string)
	resident.Address, _ = fields["address"].(string)
	resident.RegisteredVoter, _ = fields["registeredVoter"].(bool)
	return resident, nil
}
