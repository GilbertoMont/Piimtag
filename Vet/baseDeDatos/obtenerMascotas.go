package basededatos

import (
	"net/http"

	models "Vet-Unificado/Vet/Models" // Ajusta según la ruta de tus modelos
	setup "Vet-Unificado/Vet/Setup"   // Ajusta según la ruta de configuración de tu base de datos

	"github.com/gin-gonic/gin"
)

// BuscarMascotasHandler maneja la solicitud para buscar mascotas por nombre de usuario
func BuscarMascotasHandler(c *gin.Context) {
	var request models.BuscarMascotasRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	var mascotas []models.Mascotas
	// Busca mascotas asociadas al usuario por su nombre
	if err := setup.DB.Where("email = ?", usuario.Email).Find(&mascotas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var respuestas []models.MascotaResponse
	for _, m := range mascotas {
		respuestas = append(respuestas, models.MascotaResponse{
			Nombre:          m.NombreM,
			UID:             m.UID,
			Especie:         m.Especie,
			Raza:            m.Raza,
			FechaNacimiento: m.FechaNacimiento, // Cambiado aquí
			Extraviado:      m.Extraviado,
			RutaImagen:      m.RutaImagen,
		})
	}

	c.JSON(http.StatusOK, respuestas)
}
