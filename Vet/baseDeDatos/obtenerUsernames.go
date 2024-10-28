package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetColumn obtiene los emails de los usuarios que son Veterinario y SuperUsuario
func GetUsers(c *gin.Context) {
	var usuarios []models.Usuario // Cambiado a Usuario

	// Consultar todos los usuarios de tipo Veterinario y SuperUsuario
	if err := setup.DB.Where("usertype IN ?", []string{"Veterinario", "SuperUsuario"}).Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista de usuarios
}
