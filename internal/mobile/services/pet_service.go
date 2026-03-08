package services

import (
	"fmt"
	"strconv"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	mobilemodels "Vet-Unificado/internal/mobile/models"

	"github.com/google/uuid"
)

type PetsService struct{}

func NewPetsService() *PetsService {
	return &PetsService{}
}

func (s *PetsService) GetPetsByOwnerEmail(ownerEmail string) ([]mobilemodels.PetSummaryResponse, error) {
	var pets []models.Mascotas

	if err := setup.DB.Where("Email = ?", ownerEmail).Find(&pets).Error; err != nil {
		return nil, err
	}

	resp := make([]mobilemodels.PetSummaryResponse, 0, len(pets))
	for _, pet := range pets {
		resp = append(resp, mapPetToSummary(pet))
	}

	return resp, nil
}

func (s *PetsService) GetPetByUIDAndOwner(uid, ownerEmail string) (*mobilemodels.PetDetailResponse, error) {
	var pet models.Mascotas

	if err := setup.DB.Where("UID = ? AND Email = ?", uid, ownerEmail).First(&pet).Error; err != nil {
		return nil, err
	}

	res := mapPetToDetail(pet)
	return &res, nil
}

func (s *PetsService) CreatePet(ownerEmail, ownerName string, req mobilemodels.CreatePetRequest) (*mobilemodels.PetDetailResponse, error) {
	pet := models.Mascotas{
		UID:               generateShortUID(),
		NombreM:           req.Name,
		Nombre:            ownerName,
		Email:             ownerEmail,
		Especie:           req.Species,
		Raza:              req.Breed,
		Sexo:              req.Sex,
		Talla:             req.Size,
		RasgosEspecificos: req.SpecificTraits,
		FechaNacimiento:   req.BirthDate,
		Vacunacion:        intValueFromString(req.VaccinationYear),
		UltimaVezVisto:    parseDatePointer(req.LastSeen),
		Ubicacion:         req.Location,
		Latitud:           floatValue(req.Latitud),
		Longitud:          floatValue(req.Longitud),
	}

	if err := setup.DB.Create(&pet).Error; err != nil {
		return nil, err
	}

	res := mapPetToDetail(pet)
	return &res, nil
}

func (s *PetsService) UpdatePet(uid, ownerEmail string, req mobilemodels.UpdatePetRequest) (*mobilemodels.PetDetailResponse, error) {
	var pet models.Mascotas

	if err := setup.DB.Where("UID = ? AND Email = ?", uid, ownerEmail).First(&pet).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}

	if req.Name != "" {
		updates["NombreM"] = req.Name
	}
	if req.Species != "" {
		updates["Especie"] = req.Species
	}
	if req.Breed != "" {
		updates["Raza"] = req.Breed
	}
	if req.Sex != "" {
		updates["Sexo"] = req.Sex
	}
	if req.Size != "" {
		updates["Talla"] = req.Size
	}
	if req.SpecificTraits != "" {
		updates["RasgosEspecificos"] = req.SpecificTraits
	}
	if req.BirthDate != "" {
		updates["FechaNacimiento"] = req.BirthDate
	}
	if req.VaccinationYear != "" {
		updates["Vacunacion"] = intValueFromString(req.VaccinationYear)
	}
	if req.LastSeen != "" {
		updates["UltimaVezVisto"] = parseDatePointer(req.LastSeen)
	}
	if req.Location != "" {
		updates["Ubicacion"] = req.Location
	}
	if req.Latitud != nil {
		updates["Latitud"] = *req.Latitud
	}
	if req.Longitud != nil {
		updates["Longitud"] = *req.Longitud
	}

	if len(updates) == 0 {
		res := mapPetToDetail(pet)
		return &res, nil
	}

	if err := setup.DB.Model(&models.Mascotas{}).
		Where("UID = ? AND Email = ?", uid, ownerEmail).
		Updates(updates).Error; err != nil {
		return nil, err
	}

	if err := setup.DB.Where("UID = ? AND Email = ?", uid, ownerEmail).First(&pet).Error; err != nil {
		return nil, err
	}

	res := mapPetToDetail(pet)
	return &res, nil
}

func (s *PetsService) UpdatePetLocation(uid, ownerEmail string, req mobilemodels.UpdatePetLocationRequest) error {
	updates := map[string]interface{}{}

	if req.Location != "" {
		updates["Ubicacion"] = req.Location
	}
	if req.Latitud != nil {
		updates["Latitud"] = *req.Latitud
	}
	if req.Longitud != nil {
		updates["Longitud"] = *req.Longitud
	}

	if len(updates) == 0 {
		return nil
	}

	return setup.DB.Model(&models.Mascotas{}).
		Where("UID = ? AND Email = ?", uid, ownerEmail).
		Updates(updates).Error
}

func (s *PetsService) UpdateLostStatus(uid, ownerEmail string, isLost bool) error {
	return setup.DB.Model(&models.Mascotas{}).
		Where("UID = ? AND Email = ?", uid, ownerEmail).
		Update("Extraviado", isLost).Error
}

func mapPetToSummary(pet models.Mascotas) mobilemodels.PetSummaryResponse {
	var lastSeen *string
	if pet.UltimaVezVisto != nil {
		v := pet.UltimaVezVisto.Format("2006-01-02")
		lastSeen = &v
	}

	return mobilemodels.PetSummaryResponse{
		UID:      pet.UID,
		Name:     pet.NombreM,
		Species:  pet.Especie,
		Breed:    pet.Raza,
		Sex:      pet.Sexo,
		Size:     pet.Talla,
		IsLost:   pet.Extraviado,
		LastSeen: lastSeen,
		Location: stringPtrIfNotEmpty(pet.Ubicacion),
		Latitud:  floatPtr(pet.Latitud),
		Longitud: floatPtr(pet.Longitud),
	}
}

func mapPetToDetail(pet models.Mascotas) mobilemodels.PetDetailResponse {
	var birthDate *string
	var vaccinationYear *string
	var lastSeen *string

	if pet.FechaNacimiento != "" {
		birthDate = stringPtr(pet.FechaNacimiento)
	}
	if pet.UltimaVezVisto != nil {
		v := pet.UltimaVezVisto.Format("2006-01-02")
		lastSeen = &v
	}
	if pet.Vacunacion != 0 {
		v := fmt.Sprintf("%04d", pet.Vacunacion)
		vaccinationYear = &v
	}

	return mobilemodels.PetDetailResponse{
		UID:             pet.UID,
		Name:            pet.NombreM,
		OwnerName:       pet.Nombre,
		OwnerEmail:      pet.Email,
		Species:         pet.Especie,
		Breed:           pet.Raza,
		Sex:             pet.Sexo,
		Size:            pet.Talla,
		SpecificTraits:  pet.RasgosEspecificos,
		BirthDate:       birthDate,
		VaccinationYear: vaccinationYear,
		LastSeen:        lastSeen,
		Location:        stringPtrIfNotEmpty(pet.Ubicacion),
		Latitud:         floatPtr(pet.Latitud),
		Longitud:        floatPtr(pet.Longitud),
		IsLost:          pet.Extraviado,
	}
}
func generateShortUID() string {
	return uuid.New().String()[:8]
}

func floatValue(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func floatPtr(v float64) *float64 {
	return &v
}

func stringPtr(v string) *string {
	return &v
}

func stringPtrIfNotEmpty(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func intValueFromString(value string) int {
	if value == "" {
		return 0
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return n
}
