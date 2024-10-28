package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserMascotaResponse struct {
	Usuario models.Usuario  `json:"usuario"`
	Mascota models.Mascotas `json:"mascota"`
}

func GetUsuarioYMascota(c *gin.Context) {
	var req models.UidRequest

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID es requerido"})
		return
	}

	// Validate UID
	if req.Uid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID no puede estar vacío"})
		return
	}

	var mascota models.Mascotas
	var usuario models.Usuario

	// Buscar la mascota en la base de datos
	if err := setup.DB.First(&mascota, "uid = ?", req.Uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Buscar el usuario asociado a la mascota
	if err := setup.DB.First(&usuario, "email = ?", mascota.Email).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	// Envolver la respuesta en un objeto
	response := UserMascotaResponse{
		Usuario: usuario,
		Mascota: mascota,
	}
	c.JSON(http.StatusOK, response)
}
