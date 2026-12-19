package dto

// Resident represents data about a person residing in a municipality
type Resident struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Address         string `json:"address"`
	RegisteredVoter bool   `json:"registeredVoter"`
}
