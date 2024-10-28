package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetMascota(c *gin.Context) {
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

	// Buscar la mascota en la base de datos
	if err := setup.DB.First(&mascota, "uid = ?", req.Uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Envolver la respuesta en un objeto
	c.JSON(http.StatusOK, gin.H{"mascota": mascota})
}

func GetUser(c *gin.Context) {
	var req models.BuscarMascotasRequest

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID es requerido"})
		return
	}

	// Validate UID
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID no puede estar vacío"})
		return
	}

	var user models.Usuario

	// Buscar la mascota en la base de datos
	if err := setup.DB.First(&user, "email = ?", req.Email).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	// Envolver la respuesta en un objeto
	c.JSON(http.StatusOK, gin.H{"Usuario": user})
}
