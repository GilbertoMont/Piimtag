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

	// Verificar en la tabla Usuario
	var usuario mo.Usuario
	result := Set.DB.Where("email = ?", email).First(&usuario)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Manejar el error de consulta en la tabla Usuario
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos en Usuario"})
		return
	}
	// Si se encontró un registro en Usuario, retornar con exists: true
	if result.RowsAffected > 0 {
		c.JSON(http.StatusOK, gin.H{"exists": true})
		return
	}

	// Si no se encontró en Usuario, verificar en Veterinario
	var veterinario mo.Veterinarios
	result = Set.DB.Where("email = ?", email).First(&veterinario)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Manejar el error de consulta en la tabla Veterinario
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos en Veterinario"})
		return
	}
	// Si se encontró un registro en Veterinario, retornar con exists: true
	if result.RowsAffected > 0 {
		c.JSON(http.StatusOK, gin.H{"exists": true})
		return
	}

	// Si no se encontró en Usuario ni en Veterinario, verificar en Veterinaria
	var veterinaria mo.Veterinarias
	result = Set.DB.Where("email = ?", email).First(&veterinaria)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Manejar el error de consulta en la tabla Veterinaria
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error de la base de datos en Veterinaria"})
		return
	}
	// Si se encontró un registro en Veterinaria, retornar con exists: true
	if result.RowsAffected > 0 {
		c.JSON(http.StatusOK, gin.H{"exists": true})
		return
	}

	// Si no se encontró en ninguna de las tablas, retornar exists: false
	c.JSON(http.StatusOK, gin.H{"exists": false})
}

func VerificarEmailVet(c *gin.Context) {
	email := c.Query("email")

	var usuario mo.Veterinarias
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
