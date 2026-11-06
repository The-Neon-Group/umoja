package dto

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Resident represents data about a person residing in a municipality
type Resident struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Address         string `json:"address"`
	RegisteredVoter bool   `json:"registeredVoter"`
}

var residents = []Resident{
	{ID: "01", Name: "Ricki Lake", Address: "44 Autumn Park, Jackson, MS 39206", RegisteredVoter: true},
	{ID: "02", Name: "Marge Simpson", Address: "5375 Carolwood Dr, Jackson, MS 39211", RegisteredVoter: false},
	{ID: "03", Name: "Sookie Stackhouse", Address: "900 Whitworth St Apt 4, Jackson, MS 39202", RegisteredVoter: false},
}

// GetResidents responds with a list of all residents as JSON
func GetResidents(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, residents)
}

// CreateResident adds a resident from JSON received in the request body
func CreateResident(c *gin.Context) {
	var newResident Resident

	if err := c.BindJSON(&newResident); err != nil {
		return
	}

	residents = append(residents, newResident)
	c.IndentedJSON(http.StatusCreated, newResident)
}

// Get ResidentByID locates the resident whose ID value matches the id parameter
func GetResidentByID(c *gin.Context) {
	id := c.Param("id")

	for _, a := range residents {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "resident not found"})
}
