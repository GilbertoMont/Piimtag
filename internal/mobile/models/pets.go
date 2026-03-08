package mobilemodels

type PetSummaryResponse struct {
	UID      string   `json:"uid"`
	Name     string   `json:"name"`
	Species  string   `json:"species,omitempty"`
	Breed    string   `json:"breed,omitempty"`
	Sex      string   `json:"sex,omitempty"`
	Size     string   `json:"size,omitempty"`
	PhotoURL string   `json:"photo_url,omitempty"`
	IsLost   bool     `json:"is_lost"`
	LastSeen *string  `json:"last_seen,omitempty"`
	Location *string  `json:"location,omitempty"`
	Latitud  *float64 `json:"latitud,omitempty"`
	Longitud *float64 `json:"longitud,omitempty"`
}

type PetDetailResponse struct {
	UID             string   `json:"uid"`
	Name            string   `json:"name"`
	OwnerName       string   `json:"owner_name,omitempty"`
	OwnerEmail      string   `json:"owner_email,omitempty"`
	Species         string   `json:"species,omitempty"`
	Breed           string   `json:"breed,omitempty"`
	Sex             string   `json:"sex,omitempty"`
	Size            string   `json:"size,omitempty"`
	SpecificTraits  string   `json:"specific_traits,omitempty"`
	BirthDate       *string  `json:"birth_date,omitempty"`
	VaccinationYear *string  `json:"vaccination_year,omitempty"`
	LastSeen        *string  `json:"last_seen,omitempty"`
	Location        *string  `json:"location,omitempty"`
	Latitud         *float64 `json:"latitud,omitempty"`
	Longitud        *float64 `json:"longitud,omitempty"`
	PhotoURL        string   `json:"photo_url,omitempty"`
	IsLost          bool     `json:"is_lost"`
}

type CreatePetRequest struct {
	Name            string   `json:"name" binding:"required"`
	Species         string   `json:"species"`
	Breed           string   `json:"breed"`
	Sex             string   `json:"sex"`
	Size            string   `json:"size"`
	SpecificTraits  string   `json:"specific_traits"`
	BirthDate       string   `json:"birth_date"`
	VaccinationYear string   `json:"vaccination_year"`
	LastSeen        string   `json:"last_seen"`
	Location        string   `json:"location"`
	Latitud         *float64 `json:"latitud"`
	Longitud        *float64 `json:"longitud"`
	PhotoURL        string   `json:"photo_url"`
}

type UpdatePetRequest struct {
	Name            string   `json:"name"`
	Species         string   `json:"species"`
	Breed           string   `json:"breed"`
	Sex             string   `json:"sex"`
	Size            string   `json:"size"`
	SpecificTraits  string   `json:"specific_traits"`
	BirthDate       string   `json:"birth_date"`
	VaccinationYear string   `json:"vaccination_year"`
	LastSeen        string   `json:"last_seen"`
	Location        string   `json:"location"`
	Latitud         *float64 `json:"latitud"`
	Longitud        *float64 `json:"longitud"`
	PhotoURL        string   `json:"photo_url"`
}

type UpdatePetLocationRequest struct {
	Location string   `json:"location"`
	Latitud  *float64 `json:"latitud" binding:"required"`
	Longitud *float64 `json:"longitud" binding:"required"`
}

type UpdateLostStatusRequest struct {
	IsLost bool `json:"is_lost"`
}
