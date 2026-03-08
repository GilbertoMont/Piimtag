package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"Vet-Unificado/internal/mobile/dto"
	"Vet-Unificado/internal/mobile/utils"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
)

type PetsHandler struct{}

func NewPetsHandler() *PetsHandler {
	return &PetsHandler{}
}

func formatDateString(dateStr string) string {
	if strings.TrimSpace(dateStr) == "" {
		return ""
	}

	// Intenta parsear YYYY-MM-DD y devolver igual
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.Format("2006-01-02")
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02 15:04:05")
	return &s
}

func (h *PetsHandler) List(c *gin.Context) {
	userEmailValue, exists := c.Get("user_email")
	if !exists {
		utils.Fail(c, http.StatusUnauthorized, "No autorizado", "MISSING_USER_EMAIL", "")
		return
	}

	email, ok := userEmailValue.(string)
	if !ok || strings.TrimSpace(email) == "" {
		utils.Fail(c, http.StatusUnauthorized, "No autorizado", "INVALID_USER_EMAIL", "")
		return
	}

	var pets []models.Mascotas
	if err := setup.DB.
		Where("Email = ?", email).
		Order("CreatedAt DESC").
		Find(&pets).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudieron obtener las mascotas", "PETS_FETCH_ERROR", err.Error())
		return
	}

	response := make([]dto.PetListItemResponse, 0, len(pets))
	for _, pet := range pets {
		response = append(response, dto.PetListItemResponse{
			UID:             pet.UID,
			NombreMascota:   pet.NombreM,
			NombreDueno:     pet.Nombre,
			Especie:         pet.Especie,
			Raza:            pet.Raza,
			Sexo:            pet.Sexo,
			Talla:           pet.Talla,
			FechaNacimiento: formatDateString(pet.FechaNacimiento),
			Extraviado:      pet.Extraviado,
			RutaImagen:      pet.RutaImagen,
		})
	}

	utils.Success(c, http.StatusOK, "Mascotas obtenidas correctamente", response)
}

func (h *PetsHandler) Detail(c *gin.Context) {
	userEmailValue, exists := c.Get("user_email")
	if !exists {
		utils.Fail(c, http.StatusUnauthorized, "No autorizado", "MISSING_USER_EMAIL", "")
		return
	}

	email, ok := userEmailValue.(string)
	if !ok || strings.TrimSpace(email) == "" {
		utils.Fail(c, http.StatusUnauthorized, "No autorizado", "INVALID_USER_EMAIL", "")
		return
	}

	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		utils.Fail(c, http.StatusBadRequest, "UID inválido", "INVALID_UID", "")
		return
	}

	var pet models.Mascotas
	if err := setup.DB.
		Where("Uid = ?", uid).
		Where("Email = ?", email).
		First(&pet).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Mascota no encontrada", "PET_NOT_FOUND", "")
		return
	}

	response := dto.PetDetailResponse{
		UID:               pet.UID,
		NombreMascota:     pet.NombreM,
		NombreDueno:       pet.Nombre,
		Email:             pet.Email,
		Especie:           pet.Especie,
		Raza:              pet.Raza,
		Sexo:              pet.Sexo,
		Talla:             pet.Talla,
		Pedigree:          pet.Pedigree,
		RasgosEspecificos: pet.RasgosEspecificos,
		FechaNacimiento:   formatDateString(pet.FechaNacimiento),
		Vacunacion:        pet.Vacunacion,
		UltimaVezVisto:    formatTimePtr(pet.UltimaVezVisto),
		Ubicacion:         pet.Ubicacion,
		Latitud:           pet.Latitud,
		Longitud:          pet.Longitud,
		Caracteristicas:   pet.Caracteristicas,
		Recomendaciones:   pet.Recomendaciones,
		CondicionMedica:   pet.CondicionMedica,
		Extraviado:        pet.Extraviado,
		FechaExtraviado:   pet.FechaExtraviado,
		RutaImagen:        pet.RutaImagen,
		HistorialClinico:  pet.HistorialClinico,
	}

	utils.Success(c, http.StatusOK, "Mascota obtenida correctamente", response)
}
