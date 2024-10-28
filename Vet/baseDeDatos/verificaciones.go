package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	Set "Vet-Unificado/Vet/Setup"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func VerificarEmail(c *gin.Context) {
	email := c.Query("email")

	var usuario mo.Usuario
	result := Set.DB.Where("email = ?", email).First(&usuario)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Manejar el error de consulta
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos"})
		return
	}

	// Si el registro no fue encontrado, el email está disponible
	exists := result.RowsAffected > 0
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

func VerificarUID(c *gin.Context) {
	uid := c.Query("uid")

	var usuario mo.Tag
	result := Set.DB.Where("uid = ?", uid).First(&usuario)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos"})
		return
	}

	exists := result.RowsAffected > 0
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

func CheckUID(c *gin.Context) {
	uid := c.Query("uid")

	var usuario mo.Mascotas
	result := Set.DB.Where("uid = ?", uid).First(&usuario)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos"})
		return
	}

	exists := result.RowsAffected > 0
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}
